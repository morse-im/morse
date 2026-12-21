package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const (
	validEditsPath = "/chats/edits?account=a&peer=%40team&id=42"
	firstEditText  = "first"
)

type editChatService struct {
	fakeChatService

	calls []string
	edits []MessageEdit
	err   error
}

func (e *editChatService) MessageEdits(_ context.Context, account, peer string, id int) ([]MessageEdit, error) {
	if e.err != nil {
		return nil, e.err
	}
	e.calls = append(e.calls, account+"|"+peer+"|"+strconv.Itoa(id))
	return e.edits, nil
}

func TestMessageEditsEndpoint(t *testing.T) {
	chats := &editChatService{edits: []MessageEdit{{Text: firstEditText, Date: "2026-12-22 01:00"}}}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: chats})
	rec := accountRequest(handler, http.MethodGet, validEditsPath, "a", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != testNoStore || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("status = %d headers = %v body = %s", rec.Code, rec.Header(), rec.Body)
	}
	var edits []MessageEdit
	err := json.Unmarshal(rec.Body.Bytes(), &edits)
	if err != nil || len(edits) != 1 || edits[0].Text != firstEditText {
		t.Fatalf("edits = %+v, err = %v", edits, err)
	}
	if len(chats.calls) != 1 || chats.calls[0] != "a|@team|42" {
		t.Fatalf("calls = %v", chats.calls)
	}
	chats.edits = nil
	rec = accountRequest(handler, http.MethodGet, "/chats/edits?account=a&peer=%40team&id=43", "a", nil)
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("empty body = %q", rec.Body.String())
	}
}

func TestMessageEditsValidation(t *testing.T) {
	chats := &editChatService{edits: []MessageEdit{{Text: firstEditText}}}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: chats})
	for _, tc := range []struct {
		path, account string
		want          int
	}{
		{"/chats/edits?account=a&peer=%40team", "a", http.StatusBadRequest},
		{"/chats/edits?account=a&peer=%40team&id=x", "a", http.StatusBadRequest},
		{"/chats/edits?account=a&peer=%40team&id=0", "a", http.StatusBadRequest},
		{"/chats/edits?account=a&peer=+&id=42", "a", http.StatusBadRequest},
		{"/chats/edits?account=b&peer=%40team&id=42", "a", http.StatusConflict},
	} {
		if rec := accountRequest(handler, http.MethodGet, tc.path, tc.account, nil); rec.Code != tc.want {
			t.Fatalf("%s: status = %d, want %d", tc.path, rec.Code, tc.want)
		}
	}
	unavailable := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: &fakeChatService{}})
	if got := accountRequest(unavailable, http.MethodGet, validEditsPath, "a", nil).Code; got != http.StatusServiceUnavailable {
		t.Fatalf("unavailable status = %d", got)
	}
	chats.err = errors.New("archive failed")
	if got := accountRequest(handler, http.MethodGet, validEditsPath, "a", nil).Code; got != http.StatusBadGateway {
		t.Fatalf("failure status = %d", got)
	}
}
