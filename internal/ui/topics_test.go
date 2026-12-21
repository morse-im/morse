package ui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const (
	topicTitle        = "Builds"
	topicBody         = "topic message"
	topicsUnavailable = "Forum topics are unavailable."
	teamChatURL       = "/chats?peer=%40team&account=a"
)

type topicChats struct {
	fakeChatService

	topics         []Topic
	history        []Message
	topicsErr      error
	historyErr     error
	topicCalls     []string
	historyCalls   []string
	sendTopicCalls []string
}

func (t *topicChats) Topics(_ context.Context, account, peer string, limit int) ([]Topic, error) {
	t.topicCalls = append(t.topicCalls, fmt.Sprintf("%s|%s|%d", account, peer, limit))
	if t.topicsErr != nil {
		return nil, t.topicsErr
	}
	return t.topics, nil
}

func (t *topicChats) TopicHistory(_ context.Context, account, peer string, topicID, limit, beforeID int) ([]Message, error) {
	t.historyCalls = append(t.historyCalls, fmt.Sprintf("%s|%s|%d|%d|%d", account, peer, topicID, limit, beforeID))
	if t.historyErr != nil {
		return nil, t.historyErr
	}
	return t.history, nil
}

func (t *topicChats) SendTopic(_ context.Context, account, peer, text string, topicID int) error {
	t.sendTopicCalls = append(t.sendTopicCalls, fmt.Sprintf("%s|%s|%s|%d", account, peer, text, topicID))
	return nil
}

func TestForumTopicsNavigation(t *testing.T) {
	chats := &topicChats{
		topics:  []Topic{{ID: 42, Title: topicTitle, Unread: 2, Pinned: true}},
		history: []Message{{ID: 99, Text: topicBody, Date: testMessageDate}},
	}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: chats})
	page := accountRequest(handler, http.MethodGet, teamChatURL, "a", nil)
	body := page.Body.String()
	if page.Code != http.StatusOK || !strings.Contains(body, "Forum topics") || !strings.Contains(body, "topics=1") {
		t.Fatalf("conversation topics link missing: %d %s", page.Code, body)
	}
	list := accountRequest(handler, http.MethodGet, teamChatURL+"&topics=1", "a", nil).Body.String()
	for _, want := range []string{topicTitle, "2 unread", "topic=42", "Back to messages", "pinned"} {
		if !strings.Contains(list, want) {
			t.Fatalf("topic list missing %q", want)
		}
	}
	topic := accountRequest(handler, http.MethodGet, teamChatURL+"&topic=42", "a", nil).Body.String()
	for _, want := range []string{topicBody, topicTitle, "Topic:", `name="topic"`, `value="42"`} {
		if !strings.Contains(topic, want) {
			t.Fatalf("topic view missing %q", want)
		}
	}
	if strings.Contains(topic, "/chats/events") {
		t.Fatal("topic view must not open the peer-wide live stream")
	}
	if len(chats.historyCalls) != 1 || chats.historyCalls[0] != "a|@team|42|51|0" {
		t.Fatalf("history calls = %v", chats.historyCalls)
	}
	fragment := accountRequest(handler, http.MethodGet, "/chats/conversation?peer=%40team&account=a&topic=42", "a", nil)
	if fragment.Code != http.StatusOK || !strings.Contains(fragment.Body.String(), topicBody) {
		t.Fatalf("topic fragment = %d %s", fragment.Code, fragment.Body.String())
	}
}

func TestForumTopicPagingAndSend(t *testing.T) {
	history := make([]Message, 0, historyBatch+1)
	for id := 1; id <= historyBatch+1; id++ {
		history = append(history, Message{ID: id, Text: "line", Date: testMessageDate})
	}
	chats := &topicChats{topics: []Topic{{ID: 42, Title: topicTitle}}, history: history}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: chats})
	body := accountRequest(handler, http.MethodGet, "/chats/conversation?peer=%40team&account=a&topic=42&before=100", "a", nil).Body.String()
	if !strings.Contains(body, "before=2&amp;topic=42") || !strings.Contains(body, "Back to latest messages") || !strings.Contains(body, "topic=42") {
		t.Fatalf("topic paging links missing: %s", body)
	}
	if len(chats.historyCalls) != 1 || chats.historyCalls[0] != "a|@team|42|51|100" {
		t.Fatalf("paged history calls = %v", chats.historyCalls)
	}
	form := url.Values{chatAccountField: {"a"}, chatPeerField: {testPeer}, chatTextField: {"hello topic"}, "topic": {"42"}}
	sent := accountRequest(handler, http.MethodPost, "/chats/send", "a", form)
	if sent.Code != http.StatusSeeOther || sent.Header().Get("Location") != "/chats?peer=%40team&topic=42" {
		t.Fatalf("topic send = %d %q", sent.Code, sent.Header().Get("Location"))
	}
	if len(chats.sendTopicCalls) != 1 || chats.sendTopicCalls[0] != "a|@team|hello topic|42" {
		t.Fatalf("send topic calls = %v", chats.sendTopicCalls)
	}
	form.Set(chatTextField, "reply text")
	form.Set("reply-to", "7")
	replied := accountRequest(handler, http.MethodPost, "/chats/send", "a", form)
	if replied.Code != http.StatusSeeOther || chats.sentText != "reply text" || chats.sentReplyTo != 7 || len(chats.sendTopicCalls) != 1 {
		t.Fatalf("topic reply = %d sent %q/%d calls %v", replied.Code, chats.sentText, chats.sentReplyTo, chats.sendTopicCalls)
	}
	if replied.Header().Get("Location") != "/chats?peer=%40team&topic=42" {
		t.Fatalf("reply location = %q", replied.Header().Get("Location"))
	}
}

func TestForumTopicsValidation(t *testing.T) {
	chats := &topicChats{topicsErr: errors.New("offline")}
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: chats})
	body := accountRequest(handler, http.MethodGet, teamChatURL+"&topics=1", "a", nil).Body.String()
	if !strings.Contains(body, "Could not load forum topics") {
		t.Fatalf("topic error missing: %s", body)
	}
	if rec := accountRequest(handler, http.MethodGet, teamChatURL+"&topic=bad", "a", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid query topic = %d", rec.Code)
	}
	form := url.Values{chatAccountField: {"a"}, chatPeerField: {testPeer}, chatTextField: {"hello"}, "topic": {invalidValue}}
	if rec := accountRequest(handler, http.MethodPost, "/chats/send", "a", form); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid form topic = %d", rec.Code)
	}
	plain := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: &fakeChatService{}})
	if body := accountRequest(plain, http.MethodGet, teamChatURL+"&topics=1", "a", nil).Body.String(); !strings.Contains(body, topicsUnavailable) {
		t.Fatal("missing unavailable topics message")
	}
	if rec := accountRequest(plain, http.MethodGet, "/chats/conversation?peer=%40team&account=a&topic=42", "a", nil); rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), topicsUnavailable) {
		t.Fatalf("unavailable topic fragment = %d %s", rec.Code, rec.Body.String())
	}
	form.Set("topic", "42")
	if rec := accountRequest(plain, http.MethodPost, "/chats/send", "a", form); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable topic send = %d", rec.Code)
	}
}
