package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type commandChats struct{ ChatService }

func (commandChats) BotCommands(_ context.Context, account, peer string) ([]BotCommand, error) {
	if account == "a" && peer == "@demo" {
		return []BotCommand{{Command: "help", Description: "Help"}}, nil
	}
	if peer == "me" {
		return nil, nil
	}
	return nil, context.Canceled
}

func TestBotCommandsResponse(t *testing.T) {
	for _, tc := range []struct {
		query  string
		status int
		body   string
	}{
		{"account=a&peer=%40demo", http.StatusOK, `[{"command":"help","description":"Help"}]`},
		{"account=a&peer=me", http.StatusOK, "[]"},
		{"account=b&peer=me", http.StatusConflict, ""},
		{"account=a", http.StatusBadRequest, ""},
		{"account=a&peer=failed", http.StatusBadGateway, ""},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/chats/bot-commands?"+tc.query, nil)
		botCommands(w, r, Config{Accounts: []Account{{ID: "a"}}, Chats: commandChats{}})
		if w.Code != tc.status || strings.Contains(w.Body.String(), "context canceled") {
			t.Fatalf("%s: %d %s", tc.query, w.Code, w.Body)
		}
		if tc.status == http.StatusOK && (strings.TrimSpace(w.Body.String()) != tc.body || w.Header().Get("Cache-Control") != testNoStore) {
			t.Fatalf("%s: %s", tc.query, w.Body)
		}
	}
}
