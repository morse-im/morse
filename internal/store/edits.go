package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const editsSchema = `
	CREATE TABLE IF NOT EXISTS message_edits (
		account_id  TEXT NOT NULL,
		peer        TEXT NOT NULL,
		message_id  INTEGER NOT NULL,
		revision    INTEGER NOT NULL,
		text        TEXT NOT NULL,
		recorded_at TEXT NOT NULL,
		PRIMARY KEY (account_id, peer, message_id, revision)
	);
`

// MessageEdit is one earlier version of a locally archived message.
type MessageEdit struct {
	Revision   int
	Text       string
	RecordedAt time.Time
}

func recordArchivedEdit(ctx context.Context, tx *sql.Tx, accountID, peer string, id int, text string) error {
	var revision int
	err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(revision), 0) + 1
		FROM message_edits
		WHERE account_id = ? AND peer = ? AND message_id = ?
	`, accountID, peer, id).Scan(&revision)
	if err != nil {
		return fmt.Errorf("store: next edit revision: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO message_edits (account_id, peer, message_id, revision, text, recorded_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, accountID, peer, id, revision, text, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("store: record message edit: %w", err)
	}
	return nil
}

func validateMessageEditQuery(accountID, peer string, id, limit int) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(peer) == "" {
		return errors.New("store: message edit peer is required")
	}
	if id < 1 || id > math.MaxInt32 {
		return errors.New("store: message edit id is invalid")
	}
	if limit < 1 || limit > 100 {
		return errors.New("store: message edit limit must be between 1 and 100")
	}
	return nil
}

// MessageEdits returns earlier versions of one cached message, oldest first.
func (s *Store) MessageEdits(ctx context.Context, accountID, peer string, id, limit int) ([]MessageEdit, error) {
	err := validateMessageEditQuery(accountID, peer, id, limit)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT revision, text, recorded_at
		FROM message_edits
		WHERE account_id = ? AND peer = ? AND message_id = ?
		ORDER BY revision ASC
		LIMIT ?
	`, accountID, peer, id, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list message edits: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var edits []MessageEdit
	for rows.Next() {
		var (
			edit     MessageEdit
			recorded string
		)
		err = rows.Scan(&edit.Revision, &edit.Text, &recorded)
		if err != nil {
			return nil, fmt.Errorf("store: scan message edit: %w", err)
		}
		edit.RecordedAt, _ = time.Parse(time.RFC3339Nano, recorded)
		edits = append(edits, edit)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("store: iterate message edits: %w", err)
	}
	return edits, nil
}
