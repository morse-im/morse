package telegram

import (
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

func TestMarkRead(t *testing.T) {
	ctx := t.Context()
	cfg, r := actionConfig(t)
	rows := []store.ChatRecord{{Peer: "me", Title: "Saved", Unread: 3}, {Peer: actionChannel, Title: testTeamTitle, Unread: 4}}
	err := cfg.Store.SaveChats(ctx, poolAccount, rows)
	if err != nil {
		t.Fatal(err)
	}
	err = MarkRead(ctx, cfg, " ")
	if err == nil || r.last != nil {
		t.Fatal("accepted blank peer")
	}
	r.failure = context.Canceled
	err = MarkRead(ctx, cfg, actionChannel)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("lost error: %v", err)
	}
	r.failure = nil
	err = MarkRead(ctx, cfg, " me ")
	if err != nil {
		t.Fatal(err)
	}
	req, ok := r.last.(*tg.MessagesReadHistoryRequest)
	if !ok || req.MaxID != 0 {
		t.Fatalf("unexpected request: %#v", r.last)
	}
	if _, ok := req.Peer.(*tg.InputPeerSelf); !ok {
		t.Fatalf("unexpected peer: %T", req.Peer)
	}
	chats, err := cfg.Store.ArchivedChats(ctx, poolAccount)
	if err != nil || len(chats) != 2 {
		t.Fatalf("archive: %v %v", chats, err)
	}
	for _, chat := range chats {
		if chat.Unread != map[string]int{"Saved": 0, testTeamTitle: 4}[chat.Title] {
			t.Fatalf("unexpected unread: %+v", chat)
		}
	}
}

type readRPC struct{ accepted bool }

func (r readRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	req, ok := in.(*tg.ChannelsReadHistoryRequest)
	if !ok || req.MaxID != 0 {
		return errors.New("wrong channel request")
	}
	c, ok := req.Channel.(*tg.InputChannel)
	if !ok || c.ChannelID != 7 || c.AccessHash != 88 {
		return errors.New("wrong channel")
	}
	if r.accepted {
		box, ok := out.(*tg.BoolBox)
		if !ok {
			return errors.New("wrong read history response")
		}
		box.Bool = &tg.BoolTrue{}
	}
	return nil
}

func TestMarkReadChannel(t *testing.T) {
	for _, accepted := range []bool{true, false} {
		err := readHistory(t.Context(), tg.NewClient(readRPC{accepted}), &tg.InputPeerChannel{ChannelID: 7, AccessHash: 88})
		if (err == nil) != accepted {
			t.Fatalf("accepted=%t: %v", accepted, err)
		}
	}
}
