package telegram

import (
	"context"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

type topicRPC struct{ last bin.Encoder }

func (r *topicRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	r.last = in
	switch box := out.(type) {
	case *tg.MessagesForumTopics:
		box.Topics = []tg.ForumTopicClass{&tg.ForumTopicDeleted{ID: 3}, &tg.ForumTopic{ID: 42, TopMessage: 98, Title: "Builds", UnreadCount: 2, Closed: true, Pinned: true}, &tg.ForumTopic{ID: 1, Title: "General"}}
	case *tg.MessagesMessagesBox:
		box.Messages = &tg.MessagesChannelMessages{Messages: []tg.MessageClass{&tg.Message{ID: 90}, &tg.Message{ID: 89, Out: true}, &tg.MessageService{ID: 87}, &tg.Message{ID: 83, Message: "first"}}}
	case *tg.UpdatesBox:
		box.Updates = &tg.Updates{}
	}
	return nil
}

func topicConfig(t *testing.T) (Config, *topicRPC) {
	t.Helper()
	rpc := new(topicRPC)
	pool := &Pool{connect: func(ctx context.Context, _ Config, c *connection) error {
		c.serve(ctx, tg.NewClient(rpc), &tg.User{ID: 1})
		return ctx.Err()
	}}
	t.Cleanup(pool.Close)
	return Config{Pool: pool, AccountID: poolAccount}, rpc
}

func TestTopics(t *testing.T) {
	cfg, rpc := topicConfig(t)
	rows, err := Topics(t.Context(), cfg, "me", 20)
	req, ok := rpc.last.(*tg.MessagesGetForumTopicsRequest)
	if err != nil || !ok || req.Limit != 20 || req.Peer == nil || len(rows) != 2 || rows[0] != (Topic{ID: 42, Title: "Builds", Unread: 2, Closed: true, Pinned: true}) || rows[1].ID != 1 {
		t.Fatalf("topics %+v request %+v error %v", rows, req, err)
	}
}

func TestTopicHistory(t *testing.T) {
	cfg, rpc := topicConfig(t)
	rows, err := TopicHistory(t.Context(), cfg, "me", 42, 5, 90)
	req, ok := rpc.last.(*tg.MessagesGetRepliesRequest)
	if err != nil || !ok || req.MsgID != 42 || req.Peer == nil || req.OffsetID != 90 || req.Limit != 5 || len(rows) != 2 || rows[0].Text != "first" || rows[1].ID != 89 || !rows[1].Out {
		t.Fatalf("history %+v request %+v error %v", rows, req, err)
	}
}

func TestTopicSend(t *testing.T) {
	cfg, rpc := topicConfig(t)
	for _, id := range []int{42, 1} {
		err := SendTopic(t.Context(), cfg, "me", "hello", id)
		if err != nil {
			t.Fatal(err)
		}
		req, ok := rpc.last.(*tg.MessagesSendMessageRequest)
		if !ok || req.Message != "hello" || req.Peer == nil {
			t.Fatalf("send %+v", req)
		}
		if id == 1 && req.ReplyTo != nil {
			t.Fatal("General should send without a reply")
		}
		reply, ok := req.ReplyTo.(*tg.InputReplyToMessage)
		if id != 1 && (!ok || reply.ReplyToMsgID != id || reply.TopMsgID != 0) {
			t.Fatalf("wrong topic %+v", reply)
		}
	}
	err := SendTopic(t.Context(), cfg, "me", "hello", 0)
	if err == nil {
		t.Fatal("missing topic sent to General")
	}
}
