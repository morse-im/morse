package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type accountScopedChats struct {
	fakeChatService

	dialogs map[string][]Chat
	sent    []string
}

func (s *accountScopedChats) Dialogs(_ context.Context, accountID string) ([]Chat, error) {
	return s.dialogs[accountID], nil
}

func (s *accountScopedChats) History(_ context.Context, accountID, _ string, _ int) ([]Message, error) {
	return []Message{{ID: 1, Text: "message for " + accountID}}, nil
}

func (s *accountScopedChats) HistoryBefore(ctx context.Context, accountID, peer string, limit, _ int) ([]Message, error) {
	return s.History(ctx, accountID, peer, limit)
}

func (s *accountScopedChats) Send(_ context.Context, accountID, peer, text string) error {
	s.sent = append(s.sent, accountID+"|"+peer+"|"+text)
	return nil
}

func accountRequest(handler http.Handler, method, path, account string, form url.Values) *httptest.ResponseRecorder {
	var body string
	if form != nil {
		form.Set(formCSRF, testToken)
		body = form.Encode()
	}
	request := loopbackRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	request.AddCookie(&http.Cookie{Name: accountCookie, Value: account})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

const (
	aliceTeamTitle = "Alice team"
	bobTeamTitle   = "Bob team"
)

func TestAccountIsolation(t *testing.T) {
	chats := &accountScopedChats{dialogs: map[string][]Chat{
		"a": {{Peer: testPeer, Title: aliceTeamTitle}},
		"b": {{Peer: testPeer, Title: bobTeamTitle}},
	}}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: "a", DisplayName: aliceName}, {ID: "b", DisplayName: bobName}},
		Chats:    chats,
	})
	for account, titles := range map[string][2]string{
		"a": {aliceTeamTitle, bobTeamTitle},
		"b": {bobTeamTitle, aliceTeamTitle},
	} {
		page := accountRequest(handler, http.MethodGet, "/chats", account, nil).Body.String()
		if !strings.Contains(page, titles[0]) || strings.Contains(page, titles[1]) {
			t.Fatalf("%s sees wrong dialogs", account)
		}
		history := accountRequest(handler, http.MethodGet, "/chats?peer=%40team&account="+account, account, nil).Body.String()
		if !strings.Contains(history, "message for "+account) {
			t.Fatalf("%s history missing its message", account)
		}
		other := "a"
		if account == "a" {
			other = "b"
		}
		if strings.Contains(history, "message for "+other) {
			t.Fatalf("%s history leaked %s", account, other)
		}
	}
	if rec := accountRequest(handler, http.MethodGet, "/chats/conversation?peer=%40team&account=a", "b", nil); rec.Code != http.StatusConflict {
		t.Fatalf("stale account conversation status = %d", rec.Code)
	}
	form := url.Values{chatAccountField: {"b"}, chatPeerField: {testPeer}, chatTextField: {"hello"}}
	if rec := accountRequest(handler, http.MethodPost, "/chats/send", "b", form); rec.Code < 300 || rec.Code >= 400 {
		t.Fatalf("send status = %d %s", rec.Code, rec.Body.String())
	}
	if len(chats.sent) != 1 || chats.sent[0] != "b|@team|hello" {
		t.Fatalf("sent = %v", chats.sent)
	}
	wrong := url.Values{chatAccountField: {"b"}, chatPeerField: {testPeer}, chatTextField: {"wrong"}}
	if rec := accountRequest(handler, http.MethodPost, "/chats/send", "a", wrong); rec.Code != http.StatusConflict {
		t.Fatalf("cross-account send status = %d", rec.Code)
	}
}
