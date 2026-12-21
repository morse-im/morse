package telegram

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestSendOptions(t *testing.T) {
	cfg, r := actionConfig(t)
	err := SendTextOptions(t.Context(), cfg, "me", "hello", SendOptions{Silent: true})
	if err != nil {
		t.Fatal(err)
	}
	req, ok := r.last.(*tg.MessagesSendMessageRequest)
	if !ok || !req.Silent || req.Message != "hello" || req.RandomID == 0 || req.ReplyTo != nil {
		t.Fatalf("silent request = %#v", r.last)
	}
	if _, ok = req.Peer.(*tg.InputPeerSelf); !ok {
		t.Fatalf("peer = %T, want *tg.InputPeerSelf", req.Peer)
	}
	err = SendReply(t.Context(), cfg, "me", "reply", 5)
	if err != nil {
		t.Fatal(err)
	}
	req, ok = r.last.(*tg.MessagesSendMessageRequest)
	if !ok || req.Silent || req.ReplyTo == nil {
		t.Fatalf("reply request = %#v", r.last)
	}
	reply, ok := req.ReplyTo.(*tg.InputReplyToMessage)
	if !ok || reply.ReplyToMsgID != 5 {
		t.Fatalf("reply target = %#v", req.ReplyTo)
	}
}
