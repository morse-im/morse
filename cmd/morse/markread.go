package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

func (s *chatService) MarkRead(ctx context.Context, account, peer string) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	privacy, err := database.Privacy(ctx, account)
	if err != nil {
		return err
	}
	if privacy.GhostMode {
		return ui.ErrGhostMode
	}
	return telegram.MarkRead(ctx, s.config(database, account), peer)
}
