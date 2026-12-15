package telegram

import (
	"encoding/base64"
	"path/filepath"
	"testing"

	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

func TestDialogContinuation(t *testing.T) {
	ctx := t.Context()
	db, err := store.Open(ctx, store.Config{Path: filepath.Join(t.TempDir(), "page.db"), Key: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	cfg := Config{Store: db, AccountID: "one"}
	channel := &tg.PeerChannel{ChannelID: 1}
	user := &tg.PeerUser{UserID: 1}
	page := privateDialogs()
	page.Count = 10
	page.Dialogs = []tg.DialogClass{
		&tg.Dialog{Peer: channel, TopMessage: 23},
		&tg.Dialog{Peer: user, TopMessage: 23, Pinned: true},
	}
	page.Messages = []tg.MessageClass{
		&tg.Message{PeerID: user, ID: 23, Date: 111},
		&tg.Message{PeerID: channel, ID: 22, Date: 222},
		&tg.MessageService{PeerID: channel, ID: 23, Date: 333},
	}
	rows, err := storedDialogs(ctx, cfg, page)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Cursor != "" || rows[1].Cursor == "" {
		t.Fatalf("bad continuation: %+v", rows)
	}
	req, err := dialogRequest(ctx, nil, cfg, 2, rows[1].Cursor)
	if err != nil {
		t.Fatal(err)
	}
	peer, ok := req.OffsetPeer.(*tg.InputPeerChannel)
	if !ok || peer.ChannelID != 1 || peer.AccessHash != 77777 {
		t.Fatal("incorrect offset peer")
	}
	if !req.ExcludePinned || req.OffsetID != 23 || req.OffsetDate != 333 || req.Limit != 2 {
		t.Fatal("incorrect continuation offsets")
	}
	cfg.AccountID = "other"
	_, err = dialogRequest(ctx, nil, cfg, 2, rows[1].Cursor)
	if err == nil {
		t.Fatal("another account resolved the private offset")
	}
	page.Count = len(page.Dialogs)
	if dialogList(page)[1].Cursor != "" {
		t.Fatal("complete page advertised more dialogs")
	}
	page.Count = 10
	page.Messages = page.Messages[:2]
	if dialogList(page)[1].Cursor != "" {
		t.Fatal("used a pinned or unrelated message")
	}
}

func TestDialogRequestBoundaries(t *testing.T) {
	req, err := dialogRequest(t.Context(), nil, Config{}, 50, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := req.OffsetPeer.(*tg.InputPeerEmpty); !ok || req.ExcludePinned || req.OffsetID != 0 || req.OffsetDate != 0 {
		t.Fatal("first page must include pinned dialogs and start without an offset")
	}
	for _, raw := range []string{"bad", "0:1:me", "1:0:me", "2147483648:1:me", "1:2147483648:me", "1:1:unknown"} {
		cursor := base64.RawURLEncoding.EncodeToString([]byte(raw))
		_, err = dialogRequest(t.Context(), nil, Config{}, 50, cursor)
		if err == nil {
			t.Errorf("accepted invalid cursor %q", raw)
		}
	}
}
