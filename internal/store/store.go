// Package store owns the encrypted local archive.
//
// Each account has one SQLite database encrypted with a page-level VFS. The
// database, WAL, journals and temporary files are encrypted at rest; the key
// comes from the platform keystore (or, during development, from a test key).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	return store, nil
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

	var applied int
	err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE version = 1`).Scan(&applied)
	if err != nil {
		return fmt.Errorf("store: read migration state: %w", err)
	}
	if applied != 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin migration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		CREATE TABLE settings (
			key   TEXT PRIMARY KEY,
			value BLOB NOT NULL
		);
		INSERT INTO schema_migrations (version, applied_at)
		VALUES (1, datetime('now'));
	`)
	if err != nil {
		return fmt.Errorf("store: apply migration 1: %w", err)
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit migration 1: %w", err)
	}
	return nil
}
