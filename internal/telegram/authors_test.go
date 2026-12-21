package telegram

import (
	"context"
	"testing"

	"github.com/gotd/td/tg"
)

func TestDialogReadInboxMaxID(t *testing.T) {
	rows := dialogList(&tg.MessagesDialogsSlice{Dialogs: []tg.DialogClass{
		&tg.Dialog{Peer: &tg.PeerChat{ChatID: 7}, ReadInboxMaxID: 81, ReadOutboxMaxID: 90, UnreadCount: 3},
	}})
	if len(rows) != 1 || rows[0].ReadInboxMaxID != 81 {
		t.Fatalf("dialogs = %+v, want inbox boundary 81", rows)
	}
}

func TestHistoryAuthorsMissingSender(t *testing.T) {
	channel := &tg.PeerChannel{ChannelID: 9}
	rows := messageListItems(&tg.MessagesMessages{
		Chats: []tg.ChatClass{&tg.Channel{ID: 9, Title: "Daily"}, &tg.Chat{ID: 9, Title: testTeamTitle}},
		Messages: []tg.MessageClass{
			&tg.Message{ID: 4, PeerID: channel, Post: true, PostAuthor: "Editor"},
			&tg.Message{ID: 3, PeerID: channel, Post: true},
			&tg.Message{ID: 2, PeerID: channel},
			&tg.Message{ID: 1, FromID: &tg.PeerChat{ChatID: 9}},
		},
	})
	if len(rows) != 4 || rows[0].Author != testTeamTitle || rows[1].Author != "" || rows[2].Author != "Daily" || rows[3].Author != "Editor" {
		t.Fatalf("unexpected senders %+v", rows)
	}
}

func TestHistoryAuthorsAcrossBatches(t *testing.T) {
	get := func(_ context.Context, req *tg.MessagesGetHistoryRequest) (tg.MessagesMessagesClass, error) {
		if req.OffsetID == 0 {
			return &tg.MessagesChannelMessages{
				Messages: []tg.MessageClass{
					&tg.Message{ID: 5, FromID: &tg.PeerUser{UserID: 7}},
					&tg.MessageService{ID: 4},
					&tg.Message{ID: 3, FromID: &tg.PeerChannel{ChannelID: 7}},
				},
				Users: []tg.UserClass{&tg.User{ID: 7, FirstName: "Ada", LastName: "Lovelace"}},
				Chats: []tg.ChatClass{&tg.Channel{ID: 7, Title: "News"}},
			}, nil
		}
		return &tg.MessagesMessagesSlice{
			Messages: []tg.MessageClass{&tg.Message{ID: 2, FromID: &tg.PeerUser{UserID: 8}}},
			Users:    []tg.UserClass{&tg.User{ID: 8, Username: "grace"}},
		}, nil
	}
	rows, err := historyPage(t.Context(), tg.MessagesGetHistoryRequest{Limit: 3}, get)
	if err != nil || len(rows) != 3 {
		t.Fatalf("history = %+v, err = %v", rows, err)
	}
	for i, want := range []string{"@grace", "News", "Ada Lovelace"} {
		if rows[i].Author != want {
			t.Errorf("message %d author = %q, want %q", rows[i].ID, rows[i].Author, want)
		}
	}
}
