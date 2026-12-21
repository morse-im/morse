package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type draftChats struct {
	fakeChatService

	saved Draft
}

func (c *draftChats) LoadDraft(context.Context, string, string) (Draft, error) { return c.saved, nil }

func (c *draftChats) SaveDraft(_ context.Context, _, _ string, d Draft) error {
	c.saved = d
	return nil
}

func TestDraftEndpoint(t *testing.T) {
	chats := &draftChats{}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}, Chats: chats})
	form := url.Values{chatAccountField: {testAccountID}, chatPeerField: {testPeer}, chatTextField: {"  hello\n"}, "reply-to": {"9"}}
	post := func(want int) {
		t.Helper()
		req := loopbackRequest(http.MethodPost, "/chats/draft", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("POST = %d, want %d", w.Code, want)
		}
	}
	post(http.StatusForbidden)
	form.Set(formCSRF, testToken)
	post(http.StatusNoContent)
	res := withSession(t, handler, "/chats/draft?account=default&peer=@team")
	var got Draft
	if res.Code != http.StatusOK || res.Header().Get("Cache-Control") != testNoStore || json.Unmarshal(res.Body.Bytes(), &got) != nil || got != (Draft{Text: form.Get(chatTextField), ReplyTo: 9}) {
		t.Fatalf("GET = %d %s", res.Code, res.Body)
	}
	if withSession(t, handler, "/chats/draft?account=other&peer=@team").Code != http.StatusConflict {
		t.Fatal("stale account loaded")
	}
	form.Set(chatAccountField, "other")
	post(http.StatusConflict)
	form.Set(chatAccountField, testAccountID)
	form.Set("reply-to", "-1")
	post(http.StatusBadRequest)
	form.Set("reply-to", "")
	form.Set(chatTextField, strings.Repeat("x", 4097))
	post(http.StatusBadRequest)
	if chats.saved != got {
		t.Fatal("bad post replaced draft")
	}
	form.Set(chatTextField, "")
	post(http.StatusNoContent)
	if chats.saved != (Draft{}) {
		t.Fatal("draft not cleared")
	}
}
