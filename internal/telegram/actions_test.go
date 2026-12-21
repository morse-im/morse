package telegram

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

const actionChannel = "channel:7"

type actionRPC struct {
	last    bin.Encoder
	failure error
	owner   int64
}

func (r *actionRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	r.last = in
	switch box := out.(type) {
	case *tg.MessagesMessagesBox:
		box.Messages = &tg.MessagesMessages{Messages: []tg.MessageClass{&tg.Message{ID: 5, PeerID: &tg.PeerUser{UserID: r.owner}}}}
		return nil
	case *tg.UpdatesBox:
		box.Updates = &tg.UpdateShort{Update: &tg.UpdateNewChannelMessage{Message: &tg.Message{ID: 12, Out: true, Message: "copy", PeerID: &tg.PeerChannel{ChannelID: 7}}}}
	}
	return r.failure
}

func actionConfig(t *testing.T) (Config, *actionRPC) {
	t.Helper()
	ctx := t.Context()
	db, err := store.Open(ctx, store.Config{Path: filepath.Join(t.TempDir(), "actions.db"), Key: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	err = db.SetSetting(ctx, peerSetting(poolAccount, actionChannel), "88")
	if err != nil {
		t.Fatal(err)
	}
	r := &actionRPC{owner: 1}
	pool := &Pool{connect: func(ctx context.Context, _ Config, c *connection) error {
		c.serve(ctx, tg.NewClient(r), &tg.User{ID: 1})
		return ctx.Err()
	}}
	t.Cleanup(pool.Close)
	return Config{Pool: pool, AccountID: poolAccount, Store: db}, r
}

func TestActionEditDelete(t *testing.T) {
	ctx := t.Context()
	cfg, r := actionConfig(t)
	err := cfg.Store.SaveMessages(ctx, poolAccount, "me", []store.MessageRecord{{ID: 5, Out: true, Text: "old"}, {ID: 6}})
	if err != nil {
		t.Fatal(err)
	}
	err = Edit(ctx, cfg, "me", 5, "new")
	if err != nil {
		t.Fatal(err)
	}
	e, ok := r.last.(*tg.MessagesEditMessageRequest)
	if !ok || e.ID != 5 || e.Message != "new" {
		t.Fatal("wrong edit")
	}
	r.failure = errors.New("denied")
	if Edit(ctx, cfg, "me", 5, "failed") == nil || Delete(ctx, cfg, "me", 5, true) == nil {
		t.Fatal("ignored error")
	}
	rows, err := cfg.Store.ArchivedMessages(ctx, poolAccount, "me", 10)
	if err != nil || len(rows) != 2 || rows[0].Text != "new" || !rows[0].Out {
		t.Fatalf("edited archive %v %v", rows, err)
	}
	r.failure = nil
	r.owner = 2
	if Delete(ctx, cfg, "me", 5, true) == nil {
		t.Fatal("wrong peer accepted")
	}
	r.owner = 1
	err = Delete(ctx, cfg, "me", 5, false)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := r.last.(*tg.MessagesDeleteMessagesRequest)
	if !ok || d.Revoke || !slices.Equal(d.ID, []int{5}) {
		t.Fatal("wrong delete")
	}
	rows, err = cfg.Store.ArchivedMessages(ctx, poolAccount, "me", 10)
	if err != nil || len(rows) != 1 || rows[0].ID != 6 {
		t.Fatalf("deleted archive %v %v", rows, err)
	}
}

func TestActionForwardChannel(t *testing.T) {
	ctx := t.Context()
	cfg, r := actionConfig(t)
	err := Forward(ctx, cfg, "me", 5, actionChannel)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := r.last.(*tg.MessagesForwardMessagesRequest)
	if !ok || !slices.Equal(f.ID, []int{5}) || len(f.RandomID) != 1 || inputPeerKey(f.ToPeer, 1).id != 7 {
		t.Fatal("wrong forward")
	}
	rows, err := cfg.Store.ArchivedMessages(ctx, poolAccount, actionChannel, 10)
	if err != nil || len(rows) != 1 || rows[0].ID != 12 || rows[0].Text != "copy" {
		t.Fatalf("forward archive %v %v", rows, err)
	}
	if Delete(ctx, cfg, actionChannel, 12, false) == nil {
		t.Fatal("channel delete for self became global")
	}
	err = Delete(ctx, cfg, actionChannel, 12, true)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := r.last.(*tg.ChannelsDeleteMessagesRequest)
	if !ok || !slices.Equal(d.ID, []int{12}) {
		t.Fatal("wrong channel delete")
	}
	ch, ok := d.Channel.(*tg.InputChannel)
	if !ok || ch.ChannelID != 7 || ch.AccessHash != 88 {
		t.Fatal("wrong channel")
	}
}

func TestActionReact(t *testing.T) {
	cfg, r := actionConfig(t)
	for _, emoji := range []string{"👍", ""} {
		err := React(t.Context(), cfg, "me", 5, emoji)
		if err != nil {
			t.Fatal(err)
		}
		req, ok := r.last.(*tg.MessagesSendReactionRequest)
		if !ok || req.MsgID != 5 {
			t.Fatal("wrong reaction")
		}
		if emoji == "" {
			if len(req.Reaction) != 0 {
				t.Fatal("reaction retained")
			}
			continue
		}
		if len(req.Reaction) != 1 {
			t.Fatal("missing reaction")
		}
		reaction, ok := req.Reaction[0].(*tg.ReactionEmoji)
		if !ok || reaction.Emoticon != emoji {
			t.Fatal("wrong emoji")
		}
	}
}

func TestActionValidation(t *testing.T) {
	cfg, r := actionConfig(t)
	ctx := t.Context()
	for _, err := range []error{Edit(ctx, cfg, "me", 5, " "), Delete(ctx, cfg, "me", 0, true), React(ctx, cfg, " ", 5, ""), Forward(ctx, cfg, "me", 5, " "), React(ctx, cfg, "me", 1<<31, "")} {
		if err == nil || r.last != nil {
			t.Fatal("invalid action reached Telegram")
		}
	}
}
