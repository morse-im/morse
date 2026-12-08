package telegram

import (
	"context"
	"sync"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

// WatchPeer calls deliver for new messages in the selected peer until ctx is
// canceled. The peer is resolved before updates are accepted.
func WatchPeer(ctx context.Context, cfg Config, peer string, deliver func(context.Context, Message)) error {
	var targetMu sync.RWMutex
	var target peerKey
	handler := telegram.UpdateHandlerFunc(func(ctx context.Context, update tg.UpdatesClass) error {
		targetMu.RLock()
		wanted := target
		targetMu.RUnlock()
		if wanted.kind == "" {
			return nil
		}
		for _, message := range updateMessages(update) {
			if dialogPeerKey(message.PeerID) != wanted {
				continue
			}
			deliver(ctx, Message{
				ID:   message.ID,
				Out:  message.Out,
				Text: message.Message,
				Date: messageDate(message.Date),
			})
		}
		return nil
	})
	client, err := newClient(cfg, handler)
	if err != nil {
		return err
	}
	return client.Run(ctx, func(ctx context.Context) error {
		self, err := client.Self(ctx)
		if err != nil {
			return err
		}
		input, err := resolvePeer(ctx, client.API(), peer)
		if err != nil {
			return err
		}
		targetMu.Lock()
		target = inputPeerKey(input, self.ID)
		targetMu.Unlock()
		<-ctx.Done()
		return ctx.Err()
	})
}

func updateMessages(update tg.UpdatesClass) []*tg.Message {
	switch value := update.(type) {
	case *tg.Updates:
		return collectMessages(value.Updates)
	case *tg.UpdatesCombined:
		return collectMessages(value.Updates)
	case *tg.UpdateShortMessage:
		return []*tg.Message{{
			ID: value.ID, Out: value.Out, Message: value.Message, Date: value.Date,
			PeerID: &tg.PeerUser{UserID: value.UserID},
		}}
	case *tg.UpdateShortChatMessage:
		return []*tg.Message{{
			ID: value.ID, Out: value.Out, Message: value.Message, Date: value.Date,
			PeerID: &tg.PeerChat{ChatID: value.ChatID},
		}}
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
