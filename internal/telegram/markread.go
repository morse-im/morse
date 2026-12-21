package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

// MarkRead acknowledges the entire chat only on explicit user request.
func MarkRead(ctx context.Context, cfg Config, peer string) error {
	peer = strings.TrimSpace(peer)
	if peer == "" {
		return errors.New("telegram: peer is required")
	}
	err := Run(ctx, cfg, func(ctx context.Context, api *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, api, peer, cfg)
		if err != nil {
			return err
		}
		return readHistory(ctx, api, input)
	})
	if err != nil {
		return fmt.Errorf("telegram: mark chat as read: %w", err)
	}
	return clearArchivedUnread(context.WithoutCancel(ctx), cfg, peer)
}

// A zero MaxID requests the whole history, including messages outside the loaded page.
func readHistory(ctx context.Context, api *tg.Client, input tg.InputPeerClass) error {
	channel, ok := input.(*tg.InputPeerChannel)
	if !ok {
		_, err := api.MessagesReadHistory(ctx, &tg.MessagesReadHistoryRequest{Peer: input})
		return err
	}
	accepted, err := api.ChannelsReadHistory(ctx, &tg.ChannelsReadHistoryRequest{
		Channel: &tg.InputChannel{ChannelID: channel.ChannelID, AccessHash: channel.AccessHash},
	})
	if err != nil {
		return err
	}
	if !accepted {
		return errors.New("channel read acknowledgement declined")
	}
	return nil
}

func clearArchivedUnread(ctx context.Context, cfg Config, peer string) error {
	chats, err := cfg.Store.ArchivedChats(ctx, cfg.AccountID)
	if err != nil {
		return err
	}
	for _, chat := range chats {
		if chat.Peer == peer && chat.Unread != 0 {
			chat.Unread = 0
			return cfg.Store.SaveChats(ctx, cfg.AccountID, []store.ChatRecord{chat})
		}
	}
	return nil
}
