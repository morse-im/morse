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
	chatAccountField = "account"
	chatPeerField    = "peer"
	chatTextField    = "text"
	testGreeting     = "hello"
	formCSRF         = "csrf"
	testPeer         = "@team"
	testDisplayName  = "Default"
	testChatTitle    = "Team chat"
)

type fakeChatService struct {
	dialogs      []Chat
	messages     []Message
	sentPeer     string
	sentText     string
	sentReplyTo  int
	watchMessage *Message
}

func (f *fakeChatService) Dialogs(_ context.Context, _ string) ([]Chat, error) {
	return f.dialogs, nil
}

func (f *fakeChatService) History(_ context.Context, _, _ string, _ int) ([]Message, error) {
	return f.messages, nil
}

func (f *fakeChatService) HistoryBefore(_ context.Context, _, _ string, _, _ int) ([]Message, error) {
	return f.messages, nil
}

func (f *fakeChatService) Send(_ context.Context, _, peer, text string) error {
	f.sentPeer = peer
	f.sentText = text
	return nil
}

func (f *fakeChatService) Reply(_ context.Context, _, peer, text string, replyToID int) error {
	f.sentPeer = peer
	f.sentText = text
	f.sentReplyTo = replyToID
	return nil
}

func (f *fakeChatService) Watch(ctx context.Context, _, _ string, deliver func(context.Context, Message)) error {
	if f.watchMessage != nil {
		deliver(ctx, *f.watchMessage)
	}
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
	for _, want := range []string{"<h2>Chats</h2>", testChatTitle, "2 unread", "/chats?peer=%40team"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("chats page does not contain %q", want)
		}
	}
}

func TestChatEventsStream(t *testing.T) {
	service := &fakeChatService{watchMessage: &Message{ID: 9, Text: "live update", Voice: true, Date: "12:30"}}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	response := withSession(t, handler, "/chats/events?peer=%40team")
	body, _ := io.ReadAll(response.Body)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(string(body), "data-audio-url") || !strings.Contains(string(body), "live update") || !strings.Contains(string(body), "data: ") {
		t.Fatalf("stream body = %q", body)
	}
}

func TestWriteChatEvent(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeChatEvent(context.Background(), recorder, recorder, Message{ID: 9, Text: "live", Date: "12:30"}, "smoke", testPeer)
	body := recorder.Body.String()
	if !strings.Contains(body, "data: ") || !strings.Contains(body, "live") || !strings.Contains(body, "received") {
		t.Fatalf("event body = %q", body)
	}
}

func TestConversationPage(t *testing.T) {
	service := &fakeChatService{
		dialogs:  []Chat{{Peer: testPeer, Title: testChatTitle}},
		messages: []Message{{ID: 7, Text: testGreeting, Date: "10:00"}},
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
	for _, want := range []string{"Conversation with ", testChatTitle, testGreeting, `name="text"`, "data-stream=", "role=\"log\"", "reply-to=7"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("conversation page does not contain %q", want)
		}
	}
}

func TestConversationOlderPage(t *testing.T) {
	service := &fakeChatService{
		dialogs:  []Chat{{Peer: testPeer, Title: testChatTitle}},
		messages: []Message{{ID: 3, Text: "older", Date: "09:00"}},
	}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	response := withSession(t, handler, "/chats?peer=%40team&before=4")
	body, _ := io.ReadAll(response.Body)
	if !strings.Contains(string(body), "Back to latest messages") {
		t.Fatalf("older page has no return link: %q", body)
	}
	if strings.Contains(string(body), "data-stream=") {
		t.Fatal("older page must not open a live stream")
	}
}

func TestSendChatMessage(t *testing.T) {
	service := &fakeChatService{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	form := url.Values{chatAccountField: {testAccountID}, chatPeerField: {testPeer}, chatTextField: {"hello there"}, formCSRF: {testToken}}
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

func TestSendChatReply(t *testing.T) {
	service := &fakeChatService{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	form := url.Values{chatAccountField: {testAccountID}, chatPeerField: {testPeer}, chatTextField: {"replying"}, "reply-to": {"7"}, formCSRF: {testToken}}
	request := loopbackRequest(http.MethodPost, "/chats/send", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if service.sentReplyTo != 7 {
		t.Fatalf("reply-to = %d, want 7", service.sentReplyTo)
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

func TestConversationFragment(t *testing.T) {
	service := &fakeChatService{}
	handler := NewWithConfig(Config{Accounts: []Account{{ID: testAccountID}}, Chats: service})
	for _, tc := range []struct {
		query  string
		status int
	}{
		{"&account=" + testAccountID, http.StatusOK}, {"&account=other", http.StatusConflict}, {"&account=" + testAccountID + "&before=bad", http.StatusBadRequest},
	} {
		response := httptest.NewRecorder()
		request := loopbackRequest(http.MethodGet, "/chats/conversation?peer=%40team"+tc.query, nil)
		handler.ServeHTTP(response, request)
		if response.Code != tc.status {
			t.Errorf("%s: got %d, want %d", tc.query, response.Code, tc.status)
		}
		body := response.Body.String()
		if tc.status == http.StatusOK && (!strings.Contains(body, `id="chat-messages"`) || strings.Contains(body, "<html")) {
			t.Error("empty conversation needs an independent message target")
		}
	}
}

func TestHistoryAttachments(t *testing.T) {
	service := &fakeChatService{messages: []Message{{ID: 42, Author: "Group author", Attachment: "voice, 4 seconds", Downloadable: true, Voice: true}}}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}, Chats: service})
	res := withSession(t, handler, "/chats?peer=%40team")
	for _, want := range []string{"Group author", "voice, 4 seconds", "data-download", "data-audio-url"} {
		if !strings.Contains(res.Body.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestDeletedMessagePreserved(t *testing.T) {
	service := &fakeChatService{messages: []Message{{ID: 42, Text: "kept text", Deleted: true}}}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Chats:    service,
	})
	body := withSession(t, handler, "/chats?peer=%40team").Body.String()
	if !strings.Contains(body, "Deleted message preserved locally") || !strings.Contains(body, "kept text") {
		t.Fatal("deleted message marker or text missing")
	}
	if strings.Contains(body, `aria-label="Actions for message 42"`) || strings.Contains(body, `aria-label="Reply to message 42"`) {
		t.Fatal("deleted message still exposes actions or reply")
	}
}
