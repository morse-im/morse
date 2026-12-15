package ui

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

type continuedChats struct{ fakeChatService }

func (*continuedChats) MoreDialogs(_ context.Context, account, after string) ([]Chat, error) {
	if account != testAccountID || after != "a+b&c" {
		return nil, errors.New("private service error")
	}
	return []Chat{{Peer: testPeer, Title: "Team & friends"}}, nil
}

func TestDialogFragment(t *testing.T) {
	service := &continuedChats{}
	cfg := Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}, Chats: service}
	handler := NewWithConfig(cfg)
	const base = "/chats/dialogs?account=" + testAccountID
	for path, want := range map[string]int{
		base + "&after=a%2Bb%26c": http.StatusOK,
		base:                      http.StatusBadRequest,
		base + "&after=bad":       http.StatusBadGateway,
		"/chats/dialogs?account=stale&after=value": http.StatusConflict,
	} {
		response := withSession(t, handler, path)
		body := response.Body.String()
		if response.Code != want || strings.Contains(body, "private service error") {
			t.Errorf("%s: %d %s", path, response.Code, body)
		}
		if want == http.StatusOK && (!strings.Contains(body, "Team &amp; friends") || strings.Contains(body, "<html")) {
			t.Errorf("unexpected fragment: %s", body)
		}
	}
	cfg.Chats = &fakeChatService{}
	if response := withSession(t, NewWithConfig(cfg), base+"&after=value"); response.Code != http.StatusServiceUnavailable {
		t.Errorf("unsupported service: %d", response.Code)
	}
}
