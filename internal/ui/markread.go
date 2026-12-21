package ui

import (
	"context"
	"errors"
	"net/http"
)

type chatReader interface {
	MarkRead(ctx context.Context, account, peer string) error
}

func markRead(w http.ResponseWriter, r *http.Request, cfg Config) {
	if r.URL.Query().Get("account") == "" {
		http.Error(w, "Account is required", http.StatusBadRequest)
		return
	}
	account, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	service, ok := cfg.Chats.(chatReader)
	if !ok {
		http.Error(w, "Mark as read unavailable", http.StatusServiceUnavailable)
		return
	}
	err := service.MarkRead(r.Context(), account, peer)
	if errors.Is(err, ErrGhostMode) {
		http.Error(w, "Ghost Mode is on. Turn it off for this account on the Accounts page to send read receipts.", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Could not mark chat as read.", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
