package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const archiveSchema = `
	CREATE TABLE IF NOT EXISTS archived_chats (
		account_id TEXT NOT NULL,
		peer       TEXT NOT NULL,
		title      TEXT NOT NULL,
		kind       TEXT NOT NULL,
		unread     INTEGER NOT NULL DEFAULT 0,
		updated_at TEXT NOT NULL,
		PRIMARY KEY (account_id, peer)
	);
	CREATE TABLE IF NOT EXISTS archived_messages (
		account_id TEXT NOT NULL,
		peer       TEXT NOT NULL,
		message_id INTEGER NOT NULL,
		out        INTEGER NOT NULL,
		text       TEXT NOT NULL,
		date       TEXT NOT NULL,
		PRIMARY KEY (account_id, peer, message_id)
	);
	CREATE INDEX IF NOT EXISTS archived_messages_peer_date
		ON archived_messages (account_id, peer, date);
`

// ChatRecord is a locally archived dialog.
type ChatRecord struct {
	Peer      string
	Title     string
	Kind      string
	Unread    int
	UpdatedAt time.Time
}

// MessageRecord is a locally archived message.
type MessageRecord struct {
	ID      int
	Out     bool
	Text    string
	Date    time.Time
	Deleted bool
}

// SaveChats stores or updates archived dialogs without deleting dialogs that
// are absent from the current page.
func (s *Store) SaveChats(ctx context.Context, accountID string, chats []ChatRecord) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin chat archive: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, chat := range chats {
		if strings.TrimSpace(chat.Peer) == "" {
			return errors.New("store: archived chat peer is required")
		}
		updated := chat.UpdatedAt
		if updated.IsZero() {
			updated = time.Now()
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO archived_chats (account_id, peer, title, kind, unread, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(account_id, peer) DO UPDATE SET
				title = excluded.title,
				kind = excluded.kind,
				unread = excluded.unread,
				updated_at = excluded.updated_at
		`, accountID, chat.Peer, chat.Title, chat.Kind, chat.Unread, updated.UTC().Format(time.RFC3339Nano))
		if err != nil {
			return fmt.Errorf("store: archive chat %q: %w", chat.Peer, err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit chat archive: %w", err)
	}
	return nil
}

// ArchivedChats returns dialogs ordered by their last archive update.
func (s *Store) ArchivedChats(ctx context.Context, accountID string) ([]ChatRecord, error) {
	err := validateAccountID(accountID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT peer, title, kind, unread, updated_at
		FROM archived_chats
		WHERE account_id = ?
		ORDER BY updated_at DESC, title COLLATE NOCASE
	`, accountID)
	if err != nil {
		return nil, fmt.Errorf("store: list archived chats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var chats []ChatRecord
	for rows.Next() {
		var (
			chat      ChatRecord
			updatedAt string
		)
		err = rows.Scan(&chat.Peer, &chat.Title, &chat.Kind, &chat.Unread, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("store: scan archived chat: %w", err)
		}
		chat.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedAt)
		chats = append(chats, chat)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("store: iterate archived chats: %w", err)
	}
	return chats, nil
}

// SaveMessages stores or updates archived messages.
func (s *Store) SaveMessages(ctx context.Context, accountID, peer string, messages []MessageRecord) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(peer) == "" {
		return errors.New("store: archived message peer is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin message archive: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, message := range messages {
		err = saveArchivedMessage(ctx, tx, accountID, peer, message)
		if err != nil {
			return err
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit message archive: %w", err)
	}
	return nil
}

func saveArchivedMessage(ctx context.Context, tx *sql.Tx, accountID, peer string, message MessageRecord) error {
	out := 0
	if message.Out {
		out = 1
	}
	previous, exists, err := previousArchivedText(ctx, tx, accountID, peer, message.ID)
	if err != nil {
		return err
	}
	if exists && previous != message.Text {
		err = recordArchivedEdit(ctx, tx, accountID, peer, message.ID, previous)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO archived_messages (account_id, peer, message_id, out, text, date)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id, peer, message_id) DO UPDATE SET
			out = excluded.out,
			text = excluded.text,
			date = excluded.date
	`, accountID, peer, message.ID, out, message.Text, message.Date.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("store: archive message %d: %w", message.ID, err)
	}
	return nil
}

func previousArchivedText(ctx context.Context, tx *sql.Tx, accountID, peer string, id int) (string, bool, error) {
	var previous string
	err := tx.QueryRowContext(ctx, `
		SELECT text FROM archived_messages
		WHERE account_id = ? AND peer = ? AND message_id = ?
	`, accountID, peer, id).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("store: read archived message %d: %w", id, err)
	}
	return previous, true, nil
}

// ArchivedMessages returns the newest limit messages in chronological order.
func (s *Store) ArchivedMessages(ctx context.Context, accountID, peer string, limit int) ([]MessageRecord, error) {
	return s.ArchivedMessagesBefore(ctx, accountID, peer, limit, 0)
}

// ArchivedMessagesBefore returns a chronological page strictly before beforeID, or the latest page for zero.
func (s *Store) ArchivedMessagesBefore(ctx context.Context, accountID, peer string, limit, beforeID int) ([]MessageRecord, error) {
	err := validateAccountID(accountID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(peer) == "" {
		return nil, errors.New("store: archived message peer is required")
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New("store: archive message limit must be between 1 and 100")
	}
	if beforeID < 0 {
		return nil, errors.New("store: archive message cursor must not be negative")
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT message_id, out, text, date
		FROM archived_messages
		WHERE account_id = ? AND peer = ? AND (? = 0 OR message_id < ?)
		ORDER BY message_id DESC
		LIMIT ?
	`, accountID, peer, beforeID, beforeID, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list archived messages: %w", err)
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
			return nil, fmt.Errorf("store: scan archived message: %w", err)
		}
		message.Out = out != 0
		message.Date, _ = time.Parse(time.RFC3339Nano, date)
		messages = append(messages, message)
	}
	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("store: iterate archived messages: %w", err)
	}
	slices.Reverse(messages)
	return messages, nil
}
