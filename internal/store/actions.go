package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// EditArchivedMessage updates only an existing cached message, preserving its date and direction.
// Earlier text is recorded in the edit history.
func (s *Store) EditArchivedMessage(ctx context.Context, account, peer string, id int, text string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin edit archived message: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var previous string
	err = tx.QueryRowContext(ctx, `
		SELECT text FROM archived_messages
		WHERE account_id = ? AND peer = ? AND message_id = ?
	`, account, peer, id).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("store: read archived message to edit: %w", err)
	}
	if previous != text {
		err = recordArchivedEdit(ctx, tx, account, peer, id, previous)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE archived_messages SET text = ? WHERE account_id = ? AND peer = ? AND message_id = ?", text, account, peer, id)
		if err != nil {
			return fmt.Errorf("store: edit archived message: %w", err)
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit edited archived message: %w", err)
	}
	return nil
}

// RemoveArchivedMessage moves one deleted message from active offline history into the
// encrypted anti-recall archive. Deleting an uncached message is a no-op.
func (s *Store) RemoveArchivedMessage(ctx context.Context, account, peer string, id int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin remove archived message: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var (
		out  int
		text string
		date string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT out, text, date
		FROM archived_messages
		WHERE account_id = ? AND peer = ? AND message_id = ?
	`, account, peer, id).Scan(&out, &text, &date)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("store: read archived message to delete: %w", err)
	}
	deletedAt := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = tx.ExecContext(ctx, `
		INSERT INTO deleted_messages (account_id, peer, message_id, out, text, date, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(account_id, peer, message_id) DO UPDATE SET
			out = excluded.out,
			text = excluded.text,
			date = excluded.date,
			deleted_at = excluded.deleted_at
	`, account, peer, id, out, text, date, deletedAt)
	if err != nil {
		return fmt.Errorf("store: preserve deleted message: %w", err)
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM archived_messages WHERE account_id = ? AND peer = ? AND message_id = ?", account, peer, id)
	if err != nil {
		return fmt.Errorf("store: remove archived message: %w", err)
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("store: commit removed archived message: %w", err)
	}
	return nil
}
