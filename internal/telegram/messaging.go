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

// SendOptions controls optional delivery behavior for outgoing messages.
type SendOptions struct {
	Silent bool
}

// SendText sends one text message to a dialog reference, username or self.
func SendText(ctx context.Context, cfg Config, peer, text string) error {
	return SendReplyOptions(ctx, cfg, peer, text, 0, SendOptions{})
}

// SendTextOptions sends one text message with optional delivery behavior.
func SendTextOptions(ctx context.Context, cfg Config, peer, text string, options SendOptions) error {
	return SendReplyOptions(ctx, cfg, peer, text, 0, options)
}

// SendReply sends one text message, optionally replying to an earlier message.
func SendReply(ctx context.Context, cfg Config, peer, text string, replyToID int) error {
	return SendReplyOptions(ctx, cfg, peer, text, replyToID, SendOptions{})
}

// SendReplyOptions sends one text message with optional reply and delivery behavior.
func SendReplyOptions(ctx context.Context, cfg Config, peer, text string, replyToID int, options SendOptions) error {
	peer = strings.TrimSpace(peer)
	if peer == "" {
		return errors.New("telegram: peer is required")
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("telegram: message text is required")
	}
	if replyToID < 0 {
		return errors.New("telegram: reply message id must not be negative")
	}
	return Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer, cfg)
		if err != nil {
			return err
		}
		messageID, err := randomID()
		if err != nil {
			return fmt.Errorf("telegram: generate random id: %w", err)
		}
		request := &tg.MessagesSendMessageRequest{
			Peer:     input,
			Message:  text,
			RandomID: messageID,
			Silent:   options.Silent,
		}
		if replyToID > 0 {
			request.ReplyTo = &tg.InputReplyToMessage{ReplyToMsgID: replyToID}
		}
		_, err = client.MessagesSendMessage(ctx, request)
		if err != nil {
			return fmt.Errorf("telegram: send message: %w", err)
		}
		return nil
	})
}

// History returns a short text transcript of recent messages in a peer.
func History(ctx context.Context, cfg Config, peer string, limit int) (string, error) {
	messages, err := Messages(ctx, cfg, peer, limit)
	if err != nil {
		return "", err
	}
	var transcript strings.Builder
	for _, message := range messages {
		prefix := "in "
		if message.Out {
			prefix = "out"
		}
		fmt.Fprintf(&transcript, "%s %d: %s\n", prefix, message.ID, transcriptText(message.Text))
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
func resolvePeer(ctx context.Context, client *tg.Client, ref string, cfg ...Config) (tg.InputPeerClass, error) {
	if ref == "me" || ref == "self" {
		return &tg.InputPeerSelf{}, nil
	}
	if strings.Contains(ref, ":") {
		return privatePeer(ctx, ref, cfg)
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
