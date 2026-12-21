package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ErrAccountLimit is returned when the local 12-account limit is reached.
var ErrAccountLimit = errors.New("store: the 12-account limit is reached")

// ErrAccountNotFound is returned when an account is not in the local archive.
var ErrAccountNotFound = errors.New("store: account not found")

// Account is the local metadata for a signed-in Telegram account.
type Account struct {
	ID          string
	UserID      int64
	DisplayName string
	Username    string
	CreatedAt   string
	LastUsedAt  string
}

const accountsBackfill = "INSERT OR IGNORE INTO accounts (account_id, user_id, display_name, username, created_at, last_used_at) " +
	"SELECT account_id, 0, account_id, '', strftime('%Y-%m-%dT%H:%M:%fZ', updated_at), strftime('%Y-%m-%dT%H:%M:%fZ', updated_at) " +
	"FROM sessions WHERE account_id NOT IN (SELECT account_id FROM accounts) ORDER BY updated_at DESC LIMIT MAX(0, 12 - (SELECT COUNT(*) FROM accounts))"

const accountsSchema = "CREATE TABLE IF NOT EXISTS accounts (\n" +
	"  account_id TEXT PRIMARY KEY,\n" +
	"  user_id INTEGER NOT NULL,\n" +
	"  display_name TEXT NOT NULL,\n" +
	"  username TEXT NOT NULL DEFAULT '',\n" +
	"  created_at TEXT NOT NULL,\n" +
	"  last_used_at TEXT NOT NULL\n" +
	")"

// UpsertAccount records account metadata and enforces the 12-account limit.
func (s *Store) UpsertAccount(ctx context.Context, account Account) error {
	err := validateAccountID(account.ID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(account.DisplayName) == "" {
		return errors.New("store: account display name is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin account upsert: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM accounts WHERE account_id <> ?", account.ID).Scan(&count)
	if err != nil {
		return fmt.Errorf("store: count accounts: %w", err)
	}
	if count >= 12 {
		return ErrAccountLimit
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO accounts (account_id, user_id, display_name, username, created_at, last_used_at)
		VALUES (?, ?, ?, ?, strftime('%Y-%m-%dT%H:%M:%fZ','now'), strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		ON CONFLICT(account_id) DO UPDATE SET
			user_id = excluded.user_id,
			display_name = excluded.display_name,
			username = excluded.username,
			last_used_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')
	`, account.ID, account.UserID, account.DisplayName, account.Username)
	if err != nil {
		return fmt.Errorf("store: upsert account %q: %w", account.ID, err)
	}
	return tx.Commit()
}

// ListAccounts returns local accounts, most recently used first.
func (s *Store) ListAccounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT account_id, user_id, display_name, username, created_at, last_used_at
		FROM accounts
		ORDER BY last_used_at DESC, display_name COLLATE NOCASE
	`)
	if err != nil {
		return nil, fmt.Errorf("store: list accounts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	accounts := make([]Account, 0, 12)
	for rows.Next() {
		var account Account
		err = rows.Scan(&account.ID, &account.UserID, &account.DisplayName, &account.Username, &account.CreatedAt, &account.LastUsedAt)
		if err != nil {
			return nil, fmt.Errorf("store: scan account: %w", err)
		}
		accounts = append(accounts, account)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("store: iterate accounts: %w", err)
	}
	return accounts, nil
}

// RemoveAccount atomically deletes local metadata, session, history, drafts and peer settings.
// It does not revoke the Telegram session on the server.
func (s *Store) RemoveAccount(ctx context.Context, accountID string) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin account removal: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, "DELETE FROM accounts WHERE account_id = ?", accountID)
	if err != nil {
		return fmt.Errorf("store: remove account %q: %w", accountID, err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: account removal rows %q: %w", accountID, err)
	}
	if removed == 0 {
		return ErrAccountNotFound
	}
	err = deleteAccountData(ctx, tx, accountID)
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit account removal %q: %w", accountID, err)
	}
	return nil
}

func deleteAccountData(ctx context.Context, tx *sql.Tx, accountID string) error {
	for _, query := range []string{
		"DELETE FROM sessions WHERE account_id = ?",
		"DELETE FROM drafts WHERE account_id = ?",
		"DELETE FROM archived_messages WHERE account_id = ?",
		"DELETE FROM archived_chats WHERE account_id = ?",
		"DELETE FROM settings WHERE instr(key, 'telegram.peer:' || ? || ':') = 1",
	} {
		_, err := tx.ExecContext(ctx, query, accountID)
		if err != nil {
			return fmt.Errorf("store: delete local data for account %q: %w", accountID, err)
		}
	}
	return nil
}

// TouchAccount records that an account was used most recently.
func (s *Store) TouchAccount(ctx context.Context, accountID string) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, "UPDATE accounts SET last_used_at = strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE account_id = ?", accountID)
	if err != nil {
		return fmt.Errorf("store: touch account %q: %w", accountID, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: touch account %q rows: %w", accountID, err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
