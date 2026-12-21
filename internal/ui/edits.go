package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
)

// MessageEdit is one earlier version of a message kept in the local archive.
type MessageEdit struct {
	Text string `json:"text"`
	Date string `json:"date"`
}

// MessageEditsReader exposes archived edit history for a chat message.
type MessageEditsReader interface {
	MessageEdits(ctx context.Context, accountID, peer string, id int) ([]MessageEdit, error)
}

func messageEdits(w http.ResponseWriter, r *http.Request, cfg Config) {
	account, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 32)
	if err != nil || id < 1 {
		http.Error(w, "invalid message", http.StatusBadRequest)
		return
	}
	reader, ok := cfg.Chats.(MessageEditsReader)
	if !ok {
		http.Error(w, "edit history unavailable", http.StatusServiceUnavailable)
		return
	}
	edits, err := reader.MessageEdits(r.Context(), account, peer, int(id))
	if err != nil {
		http.Error(w, "could not load edit history", http.StatusBadGateway)
		return
	}
	if edits == nil {
		edits = []MessageEdit{}
	}
	data, err := json.Marshal(edits)
	if err != nil {
		http.Error(w, "could not encode edit history", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}
