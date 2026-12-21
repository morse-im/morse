package store

import (
	"context"
	"fmt"
)

// EditArchivedMessage updates only an existing cached message, preserving its date and direction.
func (s *Store) EditArchivedMessage(ctx context.Context, account, peer string, id int, text string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE archived_messages SET text = ? WHERE account_id = ? AND peer = ? AND message_id = ?", text, account, peer, id)
	if err != nil {
		return fmt.Errorf("store: edit archived message: %w", err)
	}
	return nil
}

// RemoveArchivedMessage evicts one deleted message from offline history.
func (s *Store) RemoveArchivedMessage(ctx context.Context, account, peer string, id int) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM archived_messages WHERE account_id = ? AND peer = ? AND message_id = ?", account, peer, id)
	if err != nil {
		return fmt.Errorf("store: remove archived message: %w", err)
	}
	return nil
}
