package telegram

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

type messageAction func(context.Context, *tg.Client, tg.InputPeerClass, int64) error

func runAction(ctx context.Context, cfg Config, peer string, id int, action messageAction) error {
	if strings.TrimSpace(peer) == "" {
		return errors.New("telegram: peer is required")
	}
	if id < 1 || id > math.MaxInt32 {
		return errors.New("telegram: invalid message id")
	}
	return Run(ctx, cfg, func(ctx context.Context, api *tg.Client, self *tg.User) error {
		input, err := resolvePeer(ctx, api, strings.TrimSpace(peer), cfg)
		if err != nil {
			return err
		}
		return action(ctx, api, input, self.ID)
	})
}

// Edit replaces the text of a message and updates any offline copy.
func Edit(ctx context.Context, cfg Config, peer string, id int, text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("telegram: message text is required")
	}
	return runAction(ctx, cfg, peer, id, func(ctx context.Context, api *tg.Client, input tg.InputPeerClass, _ int64) error {
		_, err := api.MessagesEditMessage(ctx, &tg.MessagesEditMessageRequest{Peer: input, ID: id, Message: text})
		if err != nil {
			return fmt.Errorf("telegram: edit message: %w", err)
		}
		return cfg.Store.EditArchivedMessage(context.WithoutCancel(ctx), cfg.AccountID, strings.TrimSpace(peer), id, text)
	})
}

// Delete removes a message from Telegram and then from the local archive.
func Delete(ctx context.Context, cfg Config, peer string, id int, revoke bool) error {
	return runAction(ctx, cfg, peer, id, func(ctx context.Context, api *tg.Client, input tg.InputPeerClass, self int64) error {
		err := deleteMessage(ctx, api, input, self, id, revoke)
		if err != nil {
			return fmt.Errorf("telegram: delete message: %w", err)
		}
		return cfg.Store.RemoveArchivedMessage(context.WithoutCancel(ctx), cfg.AccountID, strings.TrimSpace(peer), id)
	})
}

func deleteMessage(ctx context.Context, api *tg.Client, input tg.InputPeerClass, self int64, id int, revoke bool) error {
	if channel, ok := input.(*tg.InputPeerChannel); ok {
		if !revoke {
			return errors.New("channels and supergroups only support deletion for everyone")
		}
		_, err := api.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{Channel: &tg.InputChannel{ChannelID: channel.ChannelID, AccessHash: channel.AccessHash}, ID: []int{id}})
		return err
	}
	// messages.deleteMessages is account-wide and has no peer parameter.
	response, err := api.MessagesGetMessages(ctx, []tg.InputMessageClass{&tg.InputMessageID{ID: id}})
	if err != nil {
		return fmt.Errorf("verify message peer: %w", err)
	}
	for _, item := range messageList(response) {
		msg, ok := item.(*tg.Message)
		if ok && msg.ID == id && dialogPeerKey(msg.PeerID) == inputPeerKey(input, self) {
			_, err = api.MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{ID: []int{id}, Revoke: revoke})
			return err
		}
	}
	return errors.New("message not found in this chat")
}

// Forward sends a single message to target and caches the returned destination message.
func Forward(ctx context.Context, cfg Config, peer string, id int, target string) error {
	target = strings.TrimSpace(target)
	if target == "" {
		return errors.New("telegram: forward target is required")
	}
	return runAction(ctx, cfg, peer, id, func(ctx context.Context, api *tg.Client, input tg.InputPeerClass, self int64) error {
		to, err := resolvePeer(ctx, api, target, cfg)
		if err != nil {
			return err
		}
		nonce, err := randomID()
		if err != nil {
			return fmt.Errorf("telegram: generate random id: %w", err)
		}
		updates, err := api.MessagesForwardMessages(ctx, &tg.MessagesForwardMessagesRequest{FromPeer: input, ToPeer: to, ID: []int{id}, RandomID: []int64{nonce}})
		if err != nil {
			return fmt.Errorf("telegram: forward message: %w", err)
		}
		for _, msg := range updateMessages(updates) {
			if dialogPeerKey(msg.PeerID) == inputPeerKey(to, self) {
				return cfg.Store.SaveMessages(context.WithoutCancel(ctx), cfg.AccountID, target, []store.MessageRecord{{ID: msg.ID, Out: msg.Out, Text: msg.Message, Date: messageDate(msg.Date)}})
			}
		}
		return nil
	})
}

// React replaces the current reaction, or clears it for an empty emoji.
func React(ctx context.Context, cfg Config, peer string, id int, emoji string) error {
	return runAction(ctx, cfg, peer, id, func(ctx context.Context, api *tg.Client, input tg.InputPeerClass, _ int64) error {
		req := &tg.MessagesSendReactionRequest{Peer: input, MsgID: id}
		if emoji != "" {
			req.Reaction = []tg.ReactionClass{&tg.ReactionEmoji{Emoticon: emoji}}
		}
		_, err := api.MessagesSendReaction(ctx, req)
		if err != nil {
			return fmt.Errorf("telegram: react to message: %w", err)
		}
		return nil
	})
}
