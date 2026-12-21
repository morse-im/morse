package telegram

import (
	"context"
	"testing"

	"github.com/gotd/td/tg"
)

const (
	testHello     = "hello"
	testTeamTitle = "Team"
)

func TestDialogList(t *testing.T) {
	response := &tg.MessagesDialogs{
		Dialogs: []tg.DialogClass{
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 1}, UnreadCount: 2},
			&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 2}},
		},
		Users: []tg.UserClass{
			&tg.User{ID: 1, FirstName: "Alice", Username: "alice"},
		},
		Chats: []tg.ChatClass{
			&tg.Channel{ID: 2, Title: testTeamTitle, Username: "team"},
		},
	}
	dialogs := dialogList(response)
	if len(dialogs) != 2 {
		t.Fatalf("dialogs = %d, want 2", len(dialogs))
	}
	if dialogs[0].Peer != "@alice" || dialogs[0].Title != "Alice" || dialogs[0].Unread != 2 {
		t.Fatalf("user dialog = %#v", dialogs[0])
	}
	if dialogs[1].Peer != "@team" || dialogs[1].Title != testTeamTitle || dialogs[1].Kind != "channel" {
		t.Fatalf("channel dialog = %#v", dialogs[1])
	}
}

func TestMessagesBeforeRejectsNegativeCursor(t *testing.T) {
	_, err := MessagesBefore(context.Background(), Config{}, "@team", 10, -1)
	if err == nil {
		t.Fatal("negative cursor accepted")
	}
}

func TestMessageListItems(t *testing.T) {
	response := &tg.MessagesMessages{Messages: []tg.MessageClass{
		&tg.Message{ID: 8, Message: "newer", Date: 124},
		&tg.Message{ID: 7, Message: testHello, Out: true, Date: 123},
	}}
	messages := messageListItems(response)
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	if messages[0].ID != 7 || messages[0].Text != testHello || !messages[0].Out || messages[0].Date.Unix() != 123 {
		t.Fatalf("first message = %#v", messages[0])
	}
	if messages[1].ID != 8 {
		t.Fatalf("second message = %#v", messages[1])
	}
}
