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

func TestShortMessages(t *testing.T) {
	const date = 1_735_689_600
	user := peerKey{kind: peerKindUser, id: 5_000_000_001}
	chat := peerKey{kind: "chat", id: 6_000_000_002}
	for _, tc := range []struct {
		name         string
		update       tg.UpdatesClass
		peer, sender peerKey
		out          bool
	}{
		{
			name:   "incoming",
			update: &tg.UpdateShortMessage{ID: 42, UserID: user.id, Message: testHello, Date: date},
			peer:   user, sender: user,
		},
		{
			name:   "outgoing",
			update: &tg.UpdateShortMessage{ID: 42, UserID: user.id, Message: testHello, Date: date, Out: true},
			peer:   user, out: true,
		},
		{
			name:   "group",
			update: &tg.UpdateShortChatMessage{ID: 42, ChatID: chat.id, FromID: user.id, Message: testHello, Date: date},
			peer:   chat, sender: user,
		},
		{
			name: "outgoing group",
			update: &tg.UpdateShortChatMessage{
				ID: 42, ChatID: chat.id, FromID: user.id, Message: testHello, Date: date, Out: true,
			},
			peer: chat, sender: user, out: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			messages := updateMessages(tc.update)
			if len(messages) != 1 {
				t.Fatalf("got %d messages, want 1", len(messages))
			}
			msg := messages[0]
			if msg.ID != 42 || msg.Message != testHello || msg.Out != tc.out || messageDate(msg.Date).Unix() != date {
				t.Fatalf("message = %#v", msg)
			}
			if got := dialogPeerKey(msg.PeerID); got != tc.peer {
				t.Errorf("peer = %v, want %v", got, tc.peer)
			}
			from, _ := msg.GetFromID()
			if got := dialogPeerKey(from); got != tc.sender {
				t.Errorf("sender = %v, want %v", got, tc.sender)
			}
		})
	}
}

func TestInputPeerKey(t *testing.T) {
	if got := inputPeerKey(&tg.InputPeerUser{UserID: 9}, 1); got != (peerKey{kind: peerKindUser, id: 9}) {
		t.Fatalf("user key = %#v", got)
	}
	if got := inputPeerKey(&tg.InputPeerSelf{}, 1); got != (peerKey{kind: peerKindUser, id: 1}) {
		t.Fatalf("self key = %#v", got)
	}
}
