// Package store owns the encrypted local archive.
//
// The current archive is one SQLite database encrypted with a page-level VFS.
// Account IDs share the file for now; per-account archives are planned. The
// database and WAL are encrypted at rest; temporary storage is forced to
// memory. The key comes from MORSE_DB_KEY during development; the platform
// keystore is planned.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"sync"

	sqlite "gosqlite.org"
	"gosqlite.org/vfs/crypto"
)

// ErrNotFound is returned when a requested setting does not exist.
var ErrNotFound = errors.New("store: not found")

// Config describes one encrypted account database.
type Config struct {
	// Path is the database file. The parent directory is created with mode 0700.
	Path string
	// Key is the raw cipher key: 32 bytes for Adiantum, 64 bytes for AES-XTS.
	Key []byte
	// Cipher defaults to Adiantum.
	Cipher crypto.Cipher
	// PageSize defaults to 4096 and must match the database page size.
	PageSize int
}

// Store is an open encrypted account database.
type Store struct {
	db *sqlite.DB

	closeOnce sync.Once
	closeErr  error
}

// Open opens or creates an encrypted database and applies migrations.
func Open(ctx context.Context, cfg Config) (*Store, error) {
	cipher, pageSize, err := validateConfig(cfg)
	if err != nil {
		return nil, err
	}
	err = os.MkdirAll(filepath.Dir(cfg.Path), 0o700)
	if err != nil {
		return nil, fmt.Errorf("store: create directory: %w", err)
	}

	database, err := openEncryptedDatabase(cfg, cipher, pageSize)
	if err != nil {
		return nil, err
	}

	store := &Store{db: database}
	err = store.migrate(ctx)
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	err = tightenArchiveFiles(cfg.Path)
	if err != nil {
		_ = store.Close()
		return nil, err
	}
	return store, nil
}

func tightenArchiveFiles(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		err := os.Chmod(path+suffix, 0o600) // #nosec G302 -- 0600 is the restrictive archive mode.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("store: tighten archive permissions: %w", err)
		}
	}
	return nil
}

func validateConfig(cfg Config) (crypto.Cipher, int, error) {
	if cfg.Path == "" {
		return 0, 0, errors.New("store: path is required")
	}
	cipher := cfg.Cipher
	if cipher != crypto.Adiantum && cipher != crypto.AESXTS {
		return 0, 0, fmt.Errorf("store: unsupported cipher %d", cipher)
	}
	keyLength := crypto.KeyLen(cipher)
	if len(cfg.Key) != keyLength {
		return 0, 0, fmt.Errorf("store: key length is %d, want %d", len(cfg.Key), keyLength)
	}
	pageSize := cfg.PageSize
	if pageSize == 0 {
		pageSize = 4096
	}
	return cipher, pageSize, nil
}

func openEncryptedDatabase(cfg Config, cipher crypto.Cipher, pageSize int) (*sqlite.DB, error) {
	pragmas := sqlite.RecommendedPragmas()
	pragmas.TempStore = sqlite.TempStoreMemory
	if pageSize != 4096 {
		if pragmas.Extra == nil {
			pragmas.Extra = make(map[string]string)
		}
		pragmas.Extra["page_size"] = strconv.Itoa(pageSize)
	}

	database, err := crypto.Open(
		sqlite.Config{
			Path:    cfg.Path,
			Pragmas: pragmas,
			TxLock:  "immediate",
		},
		crypto.Options{
			Key:      cfg.Key,
			Cipher:   cipher,
			PageSize: pageSize,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("store: open encrypted database: %w", err)
	}
	return database, nil
}

// Close closes the database and the encryption VFS.
func (s *Store) Close() error {
	s.closeOnce.Do(func() {
		s.closeErr = s.db.Close()
	})
	return s.closeErr
}

// SetSetting stores or replaces a setting.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)
	if err != nil {
		return fmt.Errorf("store: set setting %q: %w", key, err)
	}
	return nil
}

// DeleteSession removes an account session from the encrypted archive.
func (s *Store) DeleteSession(ctx context.Context, accountID string) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE account_id = ?`, accountID)
	if err != nil {
		return fmt.Errorf("store: delete session %q: %w", accountID, err)
	}
	return nil
}

// SaveSession stores the opaque Telegram session blob for an account.
func (s *Store) SaveSession(ctx context.Context, accountID string, data []byte) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("store: session data is empty")
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO sessions (account_id, data, updated_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT(account_id) DO UPDATE SET
			data = excluded.data,
			updated_at = excluded.updated_at
	`, accountID, data)
	if err != nil {
		return fmt.Errorf("store: save session %q: %w", accountID, err)
	}
	return nil
}

// LoadSession reads the opaque Telegram session blob for an account.
func (s *Store) LoadSession(ctx context.Context, accountID string) ([]byte, error) {
	err := validateAccountID(accountID)
	if err != nil {
		return nil, err
	}
	var data []byte
	err = s.db.QueryRowContext(ctx, `SELECT data FROM sessions WHERE account_id = ?`, accountID).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("store: load session %q: %w", accountID, err)
	}
	return data, nil
}

var accountIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidateAccountID checks the CLI-visible account identifier before any
// network or archive work starts.
func ValidateAccountID(accountID string) error {
	return validateAccountID(accountID)
}

func validateAccountID(accountID string) error {
	if accountID == "" {
		return errors.New("store: session account id is required")
	}
	if !accountIDPattern.MatchString(accountID) {
		return fmt.Errorf("store: invalid session account id %q", accountID)
	}
	return nil
}

// Setting reads a setting.
func (s *Store) Setting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("store: get setting %q: %w", key, err)
	}
	return value, nil
}

//nolint:cyclop,funlen // one branch per schema version is clearer than a migration table.
func (s *Store) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL
		)
	`)
	if err != nil {
		return fmt.Errorf("store: create migration table: %w", err)
	}

	var version int
	err = s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&version)
	if err != nil {
		return fmt.Errorf("store: read migration state: %w", err)
	}
	if version > 8 {
		return fmt.Errorf("store: database schema version %d is newer than supported version 8", version)
	}

	if version < 1 {
		err = s.applyMigration(ctx, 1, `
			CREATE TABLE IF NOT EXISTS settings (
				key   TEXT PRIMARY KEY,
				value BLOB NOT NULL
			)
		`)
		if err != nil {
			return err
		}
	}
	if version < 2 {
		err = s.applyMigration(ctx, 2, `
			CREATE TABLE IF NOT EXISTS sessions (
				account_id TEXT PRIMARY KEY,
				data       BLOB NOT NULL,
				updated_at TEXT NOT NULL
			)
		`)
		if err != nil {
			return err
		}
	}
	if version < 3 {
		err = s.applyMigration(ctx, 3, accountsSchema)
		if err != nil {
			return err
		}
	}
	if version < 4 {
		err = s.applyMigration(ctx, 4, accountsBackfill)
		if err != nil {
			return err
		}
	}
	if version < 5 {
		err = s.applyMigration(ctx, 5, archiveSchema)
		if err != nil {
			return err
		}
	}
	if version < 6 {
		err = s.applyMigration(ctx, 6, draftsSchema)
		if err != nil {
			return err
		}
	}
	if version < 7 {
		err = s.applyMigration(ctx, 7, deletedSchema)
		if err != nil {
			return err
		}
	}
	if version < 8 {
		return s.applyMigration(ctx, 8, editsSchema)
	}
	return nil
}

func (s *Store) applyMigration(ctx context.Context, version int, statement string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin migration %d: %w", version, err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, statement)
	if err != nil {
		return fmt.Errorf("store: apply migration %d: %w", version, err)
	}
	result, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO schema_migrations (version, applied_at) VALUES (?, datetime('now'))`, version)
	if err != nil {
		return fmt.Errorf("store: record migration %d: %w", version, err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: read migration result %d: %w", version, err)
	}
	if inserted == 0 {
		return nil
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit migration %d: %w", version, err)
	}
	return nil
}
