package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type readChats struct {
	ChatService

	target string
	err    error
}

func (s *readChats) MarkRead(_ context.Context, account, peer string) error {
	s.target = account + "/" + peer
	return s.err
}

func TestMarkReadChat(t *testing.T) {
	for _, tc := range []struct {
		query   string
		failure error
		status  int
		target  string
	}{
		{"account=a&peer=%40team", nil, http.StatusNoContent, "a/@team"},
		{"account=b&peer=%40team", nil, http.StatusConflict, ""},
		{"peer=%40team", nil, http.StatusBadRequest, ""},
		{"account=a&peer=+", nil, http.StatusBadRequest, ""},
		{"account=a&peer=%40team", context.Canceled, http.StatusBadGateway, "a/@team"},
	} {
		s := &readChats{err: tc.failure}
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/chats/mark-read?"+tc.query, nil)
		w := httptest.NewRecorder()
		markRead(w, r, Config{Accounts: []Account{{ID: "a"}}, Chats: s})
		if w.Code != tc.status || s.target != tc.target || strings.Contains(w.Body.String(), context.Canceled.Error()) {
			t.Fatalf("%s: %d %s %q", tc.query, w.Code, s.target, w.Body)
		}
	}
}
