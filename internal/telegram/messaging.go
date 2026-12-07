package telegram

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/gotd/td/tg"
)

// SendText sends one text message to a username (with or without @) or to self.
func SendText(ctx context.Context, cfg Config, peer, text string) error {
	peer = strings.TrimSpace(peer)
	if peer == "" {
		return errors.New("telegram: peer is required")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("telegram: message text is required")
	}
	return Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer)
		if err != nil {
			return err
		}
		messageID, err := randomID()
		if err != nil {
			return fmt.Errorf("telegram: generate random id: %w", err)
		}
		_, err = client.MessagesSendMessage(ctx, &tg.MessagesSendMessageRequest{
			Peer:     input,
			Message:  text,
			RandomID: messageID,
		})
		if err != nil {
			return fmt.Errorf("telegram: send message: %w", err)
		}
		return nil
	})
}

// History returns a short text transcript of recent messages in a peer.
func History(ctx context.Context, cfg Config, peer string, limit int) (string, error) {
	peer = strings.TrimSpace(peer)
	if peer == "" {
		return "", errors.New("telegram: peer is required")
	}
	if limit < 1 || limit > 100 {
		return "", errors.New("telegram: history limit must be between 1 and 100")
	}
	var transcript strings.Builder
	err := Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer)
		if err != nil {
			return err
		}
		response, err := client.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:  input,
			Limit: limit,
		})
		if err != nil {
			return fmt.Errorf("telegram: get history: %w", err)
		}
		for _, item := range messageList(response) {
			message, ok := item.(*tg.Message)
			if !ok {
				continue
			}
			prefix := "in "
			if message.Out {
				prefix = "out"
			}
			fmt.Fprintf(&transcript, "%s %d: %s\n", prefix, message.ID, transcriptText(message.Message))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return transcript.String(), nil
}

func transcriptText(value string) string {
	text := strings.NewReplacer("\u2028", "\n", "\u2029", "\n").Replace(value)
	return strings.ReplaceAll(SanitizeTerminal(text), "\n", "\n    ")
}

func randomID() (int64, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return 0, err
	}
	return value.Int64(), nil
}

func messageList(response tg.MessagesMessagesClass) []tg.MessageClass {
	switch messages := response.(type) {
	case *tg.MessagesMessages:
		return messages.Messages
	case *tg.MessagesMessagesSlice:
		return messages.Messages
	case *tg.MessagesChannelMessages:
		return messages.Messages
	default:
		return nil
	}
}

//nolint:ireturn // gotd peer constructors share one interface.
func resolvePeer(ctx context.Context, client *tg.Client, ref string) (tg.InputPeerClass, error) {
	if ref == "me" || ref == "self" {
		return &tg.InputPeerSelf{}, nil
	}
	username := strings.TrimPrefix(ref, "@")
	if username == "" || strings.ContainsAny(username, " /\\") {
		return nil, fmt.Errorf("telegram: unsupported peer %q; use @username or me", ref)
	}
	resolved, err := client.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{Username: username})
	if err != nil {
		return nil, fmt.Errorf("telegram: resolve peer %q: %w", ref, err)
	}
	switch peer := resolved.Peer.(type) {
	case *tg.PeerUser:
		return resolveUserPeer(ref, peer.UserID, resolved.Users)
	case *tg.PeerChat:
		return &tg.InputPeerChat{ChatID: peer.ChatID}, nil
	case *tg.PeerChannel:
		return resolveChannelPeer(ref, peer.ChannelID, resolved.Chats)
	}
	return nil, fmt.Errorf("telegram: peer %q was not resolved", ref)
}

//nolint:ireturn // gotd peer constructors share one interface.
func resolveUserPeer(ref string, userID int64, users []tg.UserClass) (tg.InputPeerClass, error) {
	for _, item := range users {
		user, ok := item.(*tg.User)
		if !ok || user.ID != userID {
			continue
		}
		if user.AccessHash == 0 {
			return nil, fmt.Errorf("telegram: peer %q has no access hash", ref)
		}
		return &tg.InputPeerUser{UserID: user.ID, AccessHash: user.AccessHash}, nil
	}
	return nil, fmt.Errorf("telegram: peer %q was not resolved", ref)
}

//nolint:ireturn // gotd peer constructors share one interface.
func resolveChannelPeer(ref string, channelID int64, chats []tg.ChatClass) (tg.InputPeerClass, error) {
	for _, item := range chats {
		channel, ok := item.(*tg.Channel)
		if !ok || channel.ID != channelID {
			continue
		}
		if channel.AccessHash == 0 {
			return nil, fmt.Errorf("telegram: peer %q has no access hash", ref)
		}
		return &tg.InputPeerChannel{ChannelID: channel.ID, AccessHash: channel.AccessHash}, nil
	}
	return nil, fmt.Errorf("telegram: peer %q was not resolved", ref)
}
