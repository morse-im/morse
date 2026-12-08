package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const (
	testPeer        = "@team"
	testDisplayName = "Default"
	testChatTitle   = "Team chat"
)

type fakeChatService struct {
	dialogs  []Chat
	messages []Message
	sentPeer string
	sentText string
}

func (f *fakeChatService) Dialogs(_ context.Context, _ string) ([]Chat, error) {
	return f.dialogs, nil
}

func (f *fakeChatService) History(_ context.Context, _, _ string, _ int) ([]Message, error) {
	return f.messages, nil
}

func (f *fakeChatService) Send(_ context.Context, _, peer, text string) error {
	f.sentPeer = peer
	f.sentText = text
	return nil
}

func TestChatsPage(t *testing.T) {
	service := &fakeChatService{
		dialogs: []Chat{{Peer: testPeer, Title: testChatTitle, Unread: 2, Kind: "channel"}},
	}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	response := withSession(t, handler, "/chats")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body, _ := io.ReadAll(response.Body)
	for _, want := range []string{"<h1>Chats</h1>", testChatTitle, "2 unread", "/chats?peer=%40team"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("chats page does not contain %q", want)
		}
	}
}

func TestConversationPage(t *testing.T) {
	service := &fakeChatService{
		dialogs:  []Chat{{Peer: testPeer, Title: testChatTitle}},
		messages: []Message{{ID: 7, Text: "hello", Date: "10:00"}},
	}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	response := withSession(t, handler, "/chats?peer=%40team")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body, _ := io.ReadAll(response.Body)
	for _, want := range []string{"Conversation with Team chat", "hello", `name="text"`, "hx-sse:connect=", "since=7", "role=\"log\""} {
		if !strings.Contains(string(body), want) {
			t.Errorf("conversation page does not contain %q", want)
		}
	}
}

func TestSendChatMessage(t *testing.T) {
	service := &fakeChatService{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	form := url.Values{"peer": {testPeer}, "text": {"hello there"}, "csrf": {testToken}}
	request := loopbackRequest(http.MethodPost, "/chats/send", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if service.sentPeer != testPeer || service.sentText != "hello there" {
		t.Fatalf("sent = %q/%q", service.sentPeer, service.sentText)
	}
}

func TestChatsUnavailable(t *testing.T) {
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
	})
	response := withSession(t, handler, "/chats")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body, _ := io.ReadAll(response.Body)
	if !strings.Contains(string(body), "Chat service is unavailable") {
		t.Fatalf("body = %q", body)
	}
}
