package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

func (s *chatService) Search(ctx context.Context, accountID, peer, query string, limit, beforeID int) ([]ui.Message, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer closeDatabase()
	rows, err := telegram.Search(ctx, s.config(database, accountID), peer, query, limit, beforeID)
	if err != nil {
		return nil, err
	}
	return archivedUIMessages(messageRecords(rows)), nil
}
