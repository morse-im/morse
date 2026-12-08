package telegram

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestUpdateMessages(t *testing.T) {
	update := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateNewMessage{Message: &tg.Message{
			ID: 4, Message: testHello, Date: 123, PeerID: &tg.PeerUser{UserID: 9},
		}},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{
			ID: 5, Message: "channel", Date: 124, PeerID: &tg.PeerChannel{ChannelID: 10},
		}},
	}}
	messages := updateMessages(update)
	if len(messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(messages))
	}
	if messages[0].ID != 4 || messages[0].Message != testHello {
		t.Fatalf("first = %#v", messages[0])
	}
	if messages[1].ID != 5 {
		t.Fatalf("second = %#v", messages[1])
	}
	if messageDate(123).Unix() != 123 {
		t.Fatalf("date = %v", messageDate(123))
	}
}

func TestInputPeerKey(t *testing.T) {
	if got := inputPeerKey(&tg.InputPeerUser{UserID: 9}, 1); got != (peerKey{kind: "user", id: 9}) {
		t.Fatalf("user key = %#v", got)
	}
	if got := inputPeerKey(&tg.InputPeerSelf{}, 1); got != (peerKey{kind: "user", id: 1}) {
		t.Fatalf("self key = %#v", got)
	}
}
