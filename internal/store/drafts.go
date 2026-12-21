package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const draftsSchema = `CREATE TABLE IF NOT EXISTS drafts (
 account_id TEXT NOT NULL,
 peer TEXT NOT NULL,
 text TEXT NOT NULL,
 reply_to INTEGER NOT NULL CHECK (reply_to BETWEEN 0 AND 2147483647),
 PRIMARY KEY (account_id, peer)
)`

// Draft holds the unsent composer contents. Zero ReplyTo means no reply.
type Draft struct {
	Text    string
	ReplyTo int
}

// LoadDraft returns the empty draft when this conversation has no saved input.
func (s *Store) LoadDraft(ctx context.Context, accountID, peer string) (Draft, error) {
	var d Draft
	err := s.db.QueryRowContext(ctx, "SELECT text, reply_to FROM drafts WHERE account_id = ? AND peer = ?", accountID, peer).Scan(&d.Text, &d.ReplyTo)
	if errors.Is(err, sql.ErrNoRows) {
		return Draft{}, nil
	}
	if err != nil {
		return Draft{}, fmt.Errorf("store: load draft: %w", err)
	}
	return d, nil
}

// SaveDraft replaces one conversation's draft or deletes it when cleared.
func (s *Store) SaveDraft(ctx context.Context, accountID, peer string, d Draft) error {
	if strings.TrimSpace(peer) == "" {
		return errors.New("store: draft peer is required")
	}
	if d == (Draft{}) {
		_, err := s.db.ExecContext(ctx, "DELETE FROM drafts WHERE account_id = ? AND peer = ?", accountID, peer)
		return err
	}
	// Check membership in the write itself so a delayed autosave cannot undo removal.
	result, err := s.db.ExecContext(ctx, `
  INSERT INTO drafts (account_id, peer, text, reply_to)
  SELECT account_id, ?, ?, ? FROM accounts WHERE account_id = ?
  ON CONFLICT(account_id, peer) DO UPDATE SET text = excluded.text, reply_to = excluded.reply_to
 `, peer, d.Text, d.ReplyTo, accountID)
	if err != nil {
		return fmt.Errorf("store: save draft: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: draft rows: %w", err)
	}
	if rows == 0 {
		return ErrAccountNotFound
	}
	return nil
}
