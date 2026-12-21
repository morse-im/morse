package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type optionChats struct {
	ChatService

	called string
	err    error
}

func (s *optionChats) DialogOption(_ context.Context, account, peer, action string) (bool, bool, error) {
	s.called = account + "/" + peer + "/" + action
	return true, false, s.err
}

func TestDialogOptions(t *testing.T) {
	for _, tc := range []struct {
		account, action string
		failure         error
		code            int
	}{
		{"a", "status", nil, http.StatusOK},
		{"a", "pin", nil, http.StatusNoContent},
		{"a", "unpin", nil, http.StatusNoContent},
		{"a", "mute", nil, http.StatusNoContent},
		{"a", "unmute", nil, http.StatusNoContent},
		{"a", testActionDelete, nil, http.StatusBadRequest},
		{"b", "mute", nil, http.StatusConflict},
		{"a", "pin", context.Canceled, http.StatusBadGateway},
	} {
		s := &optionChats{err: tc.failure}
		w := httptest.NewRecorder()
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/chats/options?peer=%40team&account="+tc.account, strings.NewReader("action="+tc.action))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		dialogOptions(w, r, Config{Accounts: []Account{{ID: "a"}}, Chats: s})
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
		want := "a/@team/" + tc.action
		if tc.code == http.StatusBadRequest || tc.code == http.StatusConflict {
			want = ""
		}
		if s.called != want {
			t.Fatal(tc, s.called)
		}
		if tc.code == http.StatusOK && strings.TrimSpace(w.Body.String()) != `{"pinned":true,"muted":false}` {
			t.Fatal(w.Body.String())
		}
	}
}
