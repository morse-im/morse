package ui

import (
	"context"
	"net/http"
)

// BotCommand is a named action available for insertion into a draft.
type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

type botCommandSource interface {
	BotCommands(ctx context.Context, account, peer string) ([]BotCommand, error)
}

func botCommands(w http.ResponseWriter, r *http.Request, cfg Config) {
	account, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	service, ok := cfg.Chats.(botCommandSource)
	if !ok {
		http.Error(w, "Bot commands unavailable", http.StatusServiceUnavailable)
		return
	}
	rows, err := service.BotCommands(r.Context(), account, peer)
	if err != nil {
		http.Error(w, "Could not load bot commands.", http.StatusBadGateway)
		return
	}
	if rows == nil {
		rows = []BotCommand{}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, rows)
}
