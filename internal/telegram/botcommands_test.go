package telegram

import (
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/tg"
)

func TestBotCommandsForUser(t *testing.T) {
	peer := &tg.InputPeerUser{UserID: 42, AccessHash: 99}
	get := func(_ context.Context, id tg.InputUserClass) (*tg.UsersUserFull, error) {
		u, ok := id.(*tg.InputUser)
		if !ok || u.UserID != 42 || u.AccessHash != 99 {
			t.Fatalf("wrong user: %v", id)
		}
		return &tg.UsersUserFull{FullUser: tg.UserFull{BotInfo: tg.BotInfo{Commands: []tg.BotCommand{{Command: "help", Description: "Show help"}, {Command: "bad name"}, {Command: "next_2"}}}}}, nil
	}
	rows, err := userBotCommands(t.Context(), peer, get)
	if err != nil || len(rows) != 2 || rows[0].Command != "help" || rows[0].Description != "Show help" || rows[1].Command != "next_2" {
		t.Fatalf("commands %v: %v", rows, err)
	}
	rows, err = userBotCommands(t.Context(), &tg.InputPeerChat{ChatID: 42}, get)
	if err != nil || len(rows) != 0 {
		t.Fatalf("group commands %v: %v", rows, err)
	}
}

func TestBotCommandsLookupFailure(t *testing.T) {
	_, err := userBotCommands(t.Context(), &tg.InputPeerUser{}, func(context.Context, tg.InputUserClass) (*tg.UsersUserFull, error) { return nil, context.Canceled })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("lookup error: %v", err)
	}
}
