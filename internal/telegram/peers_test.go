package telegram

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

func privateDialogs() *tg.MessagesDialogsSlice {
	return &tg.MessagesDialogsSlice{
		Dialogs: []tg.DialogClass{
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 1}},
			&tg.Dialog{Peer: &tg.PeerChat{ChatID: 1}},
			&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 1}},
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 2}},
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 3}},
			&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 4}},
		},
		Users: []tg.UserClass{
			&tg.User{ID: 1, AccessHash: -987654},
			&tg.User{ID: 2, Self: true, Username: "mine"},
			&tg.User{ID: 3},
		},
		Chats: []tg.ChatClass{
			&tg.Chat{ID: 1},
			&tg.Channel{ID: 1, AccessHash: 77777},
			&tg.Channel{ID: 4, Min: true, AccessHash: 123},
		},
	}
}

func TestPrivateDialogReferences(t *testing.T) {
	dialogs := dialogList(privateDialogs())
	for i, want := range []string{"user:1", "chat:1", "channel:1", "me", "", ""} {
		if dialogs[i].Peer != want {
			t.Errorf("dialog %d peer = %q, want %q", i, dialogs[i].Peer, want)
		}
	}
	if dialogs[3].Title != "Saved Messages" {
		t.Errorf("saved title = %q", dialogs[3].Title)
	}
}

func TestStoredDialogResolution(t *testing.T) {
	ctx := t.Context()
	db, err := store.Open(ctx, store.Config{Path: filepath.Join(t.TempDir(), "dialogs.db"), Key: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	first := Config{AccountID: "one", Store: db}
	second := Config{AccountID: "two", Store: db}
	dialogs, err := storedDialogs(ctx, first, privateDialogs())
	if err != nil {
		t.Fatal(err)
	}
	for _, dialog := range dialogs[:3] {
		_, err := resolvePeer(ctx, nil, dialog.Peer, second)
		if err == nil {
			t.Errorf("another account resolved %q", dialog.Peer)
		}
	}
	other := privateDialogs()
	other.Users[0] = &tg.User{ID: 1, AccessHash: 42}
	_, err = storedDialogs(ctx, second, other)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []tg.InputPeerClass{
		&tg.InputPeerUser{UserID: 1, AccessHash: -987654},
		&tg.InputPeerChat{ChatID: 1},
		&tg.InputPeerChannel{ChannelID: 1, AccessHash: 77777},
		&tg.InputPeerSelf{},
	} {
		got, err := resolvePeer(ctx, nil, dialogs[i].Peer, first)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("dialog %d resolved to %T, error %v", i, got, err)
		}
	}
}

func TestRejectPrivatePeer(t *testing.T) {
	for _, ref := range []string{"user:0", "chat:-1", "chat:01", "channel:1:123", "other:1", "user:1"} {
		_, err := resolvePeer(t.Context(), nil, ref)
		if err == nil {
			t.Errorf("accepted %q", ref)
		}
	}
}
