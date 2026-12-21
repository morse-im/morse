package telegram

import (
	"context"
	"time"

	"github.com/gotd/td/tg"
)

// WatchPeer calls deliver for new messages in the selected peer until ctx is
// canceled. The peer is resolved before updates are accepted.
func WatchPeer(ctx context.Context, cfg Config, peer string, deliver func(context.Context, Message)) error {
	if cfg.Pool == nil {
		cfg.Pool = &Pool{}
		defer cfg.Pool.Close()
	}
	c, err := cfg.Pool.acquire(ctx, cfg)
	if err != nil {
		return err
	}
	return c.run(ctx, func(ctx context.Context, api *tg.Client, self *tg.User) error {
		input, err := resolvePeer(ctx, api, peer, cfg)
		if err != nil {
			return err
		}
		return c.listen(ctx, inputPeerKey(input, self.ID), deliver)
	})
}

func updateMessages(update tg.UpdatesClass) []*tg.Message {
	switch value := update.(type) {
	case *tg.UpdateShort:
		return collectMessages([]tg.UpdateClass{value.Update})
	case *tg.Updates:
		return collectMessages(value.Updates)
	case *tg.UpdatesCombined:
		return collectMessages(value.Updates)
	case *tg.UpdateShortMessage:
		peer := &tg.PeerUser{UserID: value.UserID}
		msg := &tg.Message{ID: value.ID, PeerID: peer, Message: value.Message, Date: value.Date}
		msg.SetOut(value.Out)
		// For outgoing messages UserID identifies the recipient. The self ID is absent.
		if !value.Out {
			msg.SetFromID(peer)
		}
		return []*tg.Message{msg}
	case *tg.UpdateShortChatMessage:
		msg := &tg.Message{
			ID: value.ID, Message: value.Message, Date: value.Date,
			PeerID: &tg.PeerChat{ChatID: value.ChatID},
		}
		msg.SetOut(value.Out)
		msg.SetFromID(&tg.PeerUser{UserID: value.FromID})
		return []*tg.Message{msg}
	default:
		return nil
	}
}

func collectMessages(updates []tg.UpdateClass) []*tg.Message {
	var messages []*tg.Message
	for _, update := range updates {
		switch value := update.(type) {
		case *tg.UpdateNewMessage:
			messages = append(messages, messageFromClass(value.Message)...)
		case *tg.UpdateNewChannelMessage:
			messages = append(messages, messageFromClass(value.Message)...)
		}
	}
	return messages
}

func messageFromClass(value tg.MessageClass) []*tg.Message {
	message, ok := value.(*tg.Message)
	if !ok {
		return nil
	}
	return []*tg.Message{message}
}

func messageDate(seconds int) time.Time {
	return time.Unix(int64(seconds), 0)
}

func inputPeerKey(peer tg.InputPeerClass, selfID int64) peerKey {
	switch value := peer.(type) {
	case *tg.InputPeerUser:
		return peerKey{kind: "user", id: value.UserID}
	case *tg.InputPeerChat:
		return peerKey{kind: "chat", id: value.ChatID}
	case *tg.InputPeerChannel:
		return peerKey{kind: "channel", id: value.ChannelID}
	case *tg.InputPeerSelf:
		return peerKey{kind: "user", id: selfID}
	default:
		return peerKey{}
	}
}
