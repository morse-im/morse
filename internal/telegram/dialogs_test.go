package telegram

import (
	"testing"

	"github.com/gotd/td/tg"
)

const testHello = "hello"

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
			&tg.Channel{ID: 2, Title: "Team", Username: "team"},
		},
	}
	dialogs := dialogList(response)
	if len(dialogs) != 2 {
		t.Fatalf("dialogs = %d, want 2", len(dialogs))
	}
	if dialogs[0].Peer != "@alice" || dialogs[0].Title != "Alice" || dialogs[0].Unread != 2 {
		t.Fatalf("user dialog = %#v", dialogs[0])
	}
	if dialogs[1].Peer != "@team" || dialogs[1].Title != "Team" || dialogs[1].Kind != "channel" {
		t.Fatalf("channel dialog = %#v", dialogs[1])
	}
}

func TestMessageListItems(t *testing.T) {
	response := &tg.MessagesMessages{Messages: []tg.MessageClass{
		&tg.Message{ID: 7, Message: testHello, Out: true, Date: 123},
	}}
	messages := messageListItems(response)
	if len(messages) != 1 {
		t.Fatalf("messages = %d, want 1", len(messages))
	}
	if messages[0].ID != 7 || messages[0].Text != "hello" || !messages[0].Out || messages[0].Date.Unix() != 123 {
		t.Fatalf("message = %#v", messages[0])
	}
}
