package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

func (s *chatService) BotCommands(ctx context.Context, accountID, peer string) ([]ui.BotCommand, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer closeDatabase()
	rows, err := telegram.BotCommands(ctx, s.config(database, accountID), peer)
	if err != nil {
		return nil, err
	}
	commands := make([]ui.BotCommand, len(rows))
	for i, row := range rows {
		commands[i] = ui.BotCommand(row)
	}
	return commands, nil
}
