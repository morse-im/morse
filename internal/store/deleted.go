package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const deletedSchema = `
	CREATE TABLE IF NOT EXISTS deleted_messages (
		account_id TEXT NOT NULL,
		peer       TEXT NOT NULL,
		message_id INTEGER NOT NULL,
		out        INTEGER NOT NULL,
		text       TEXT NOT NULL,
		date       TEXT NOT NULL,
		deleted_at TEXT NOT NULL,
		PRIMARY KEY (account_id, peer, message_id)
	);
	CREATE INDEX IF NOT EXISTS deleted_messages_peer_date
		ON deleted_messages (account_id, peer, date);
`

// DeletedMessagesBefore returns preserved deleted messages ordered chronologically.
func (s *Store) DeletedMessagesBefore(ctx context.Context, accountID, peer string, limit, beforeID int) ([]MessageRecord, error) {
	err := validateAccountID(accountID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(peer) == "" {
		return nil, errors.New("store: deleted message peer is required")
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New("store: deleted message limit must be between 1 and 100")
	}
	if beforeID < 0 {
		return nil, errors.New("store: deleted message cursor must not be negative")
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT message_id, out, text, date
		FROM deleted_messages
		WHERE account_id = ? AND peer = ? AND (? = 0 OR message_id < ?)
		ORDER BY message_id DESC
		LIMIT ?
	`, accountID, peer, beforeID, beforeID, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list deleted messages: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var messages []MessageRecord
	for rows.Next() {
		var (
			message MessageRecord
			out     int
			date    string
		)
		err = rows.Scan(&message.ID, &out, &message.Text, &date)
		if err != nil {
			return nil, fmt.Errorf("store: scan deleted message: %w", err)
		}
		message.Out = out != 0
		message.Deleted = true
		message.Date, _ = time.Parse(time.RFC3339Nano, date)
		messages = append(messages, message)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("store: iterate deleted messages: %w", err)
	}
	slices.Reverse(messages)
	return messages, nil
}
