package telegram

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

// Dialog is one Telegram dialog with a peer reference usable by the CLI and
// the local UI. Peer is empty when the current resolver cannot address it.
type Dialog struct {
	ID     int64
	Peer   string
	Title  string
	Kind   string
	Unread int
}

// Message is one Telegram message in a conversation.
type Message struct {
	ID   int
	Out  bool
	Text string
	Date time.Time
}

// Dialogs returns recent dialogs for an authenticated account.
func Dialogs(ctx context.Context, cfg Config, limit int) ([]Dialog, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("telegram: chats limit must be between 1 and 100")
	}
	var result []Dialog
	err := Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		response, err := client.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
			OffsetPeer: &tg.InputPeerEmpty{},
			Limit:      limit,
		})
		if err != nil {
			return fmt.Errorf("telegram: request dialogs: %w", err)
		}
		result = dialogList(response)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func dialogList(response tg.MessagesDialogsClass) []Dialog {
	dialogs, users, chats := dialogParts(response)
	titles := make(map[peerKey]string, len(users)+len(chats))
	usernames := make(map[peerKey]string, len(users)+len(chats))
	for _, item := range users {
		user, ok := item.(*tg.User)
		if !ok {
			continue
		}
		key := peerKey{kind: peerKindUser, id: user.ID}
		titles[key] = userTitle(user)
		if user.Username != "" {
			usernames[key] = "@" + user.Username
		}
	}
	for _, item := range chats {
		switch chat := item.(type) {
		case *tg.Chat:
			titles[peerKey{kind: peerKindChat, id: chat.ID}] = chat.Title
		case *tg.Channel:
			key := peerKey{kind: peerKindChannel, id: chat.ID}
			titles[key] = chat.Title
			if chat.Username != "" {
				usernames[key] = "@" + chat.Username
			}
		}
	}
	result := make([]Dialog, 0, len(dialogs))
	for _, item := range dialogs {
		dialog, ok := item.(*tg.Dialog)
		if !ok {
			continue
		}
		key := dialogPeerKey(dialog.Peer)
		result = append(result, Dialog{
			ID:     dialogPeerID(dialog.Peer),
			Peer:   usernames[key],
			Title:  titles[key],
			Kind:   key.kind,
			Unread: dialog.UnreadCount,
		})
	}
	return result
}

// Messages returns recent messages for a peer.
func Messages(ctx context.Context, cfg Config, peer string, limit int) ([]Message, error) {
	return MessagesBefore(ctx, cfg, peer, limit, 0)
}

// MessagesBefore returns messages older than beforeID, or the latest page when
// beforeID is zero.
func MessagesBefore(ctx context.Context, cfg Config, peer string, limit, beforeID int) ([]Message, error) {
	peer = strings.TrimSpace(peer)
	if peer == "" {
		return nil, errors.New("telegram: peer is required")
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New("telegram: history limit must be between 1 and 100")
	}
	if beforeID < 0 {
		return nil, errors.New("telegram: history cursor must not be negative")
	}
	var messages []Message
	err := Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer)
		if err != nil {
			return err
		}
		response, err := client.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:     input,
			Limit:    limit,
			OffsetID: beforeID,
		})
		if err != nil {
			return fmt.Errorf("telegram: get history: %w", err)
		}
		messages = messageListItems(response)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func messageListItems(response tg.MessagesMessagesClass) []Message {
	items := messageList(response)
	messages := make([]Message, 0, len(items))
	for _, item := range slices.Backward(items) {
		message, ok := item.(*tg.Message)
		if !ok {
			continue
		}
		messages = append(messages, Message{
			ID:   message.ID,
			Out:  message.Out,
			Text: message.Message,
			Date: time.Unix(int64(message.Date), 0),
		})
	}
	return messages
}

func dialogParts(result tg.MessagesDialogsClass) ([]tg.DialogClass, []tg.UserClass, []tg.ChatClass) {
	switch value := result.(type) {
	case *tg.MessagesDialogs:
		return value.Dialogs, value.Users, value.Chats
	case *tg.MessagesDialogsSlice:
		return value.Dialogs, value.Users, value.Chats
	default:
		return nil, nil, nil
	}
}

const (
	peerKindUser    = "user"
	peerKindChat    = "chat"
	peerKindChannel = "channel"
)

type peerKey struct {
	kind string
	id   int64
}

func dialogPeerKey(peer tg.PeerClass) peerKey {
	switch value := peer.(type) {
	case *tg.PeerUser:
		return peerKey{kind: peerKindUser, id: value.UserID}
	case *tg.PeerChat:
		return peerKey{kind: peerKindChat, id: value.ChatID}
	case *tg.PeerChannel:
		return peerKey{kind: peerKindChannel, id: value.ChannelID}
	default:
		return peerKey{}
	}
}

func dialogPeerID(peer tg.PeerClass) int64 {
	return dialogPeerKey(peer).id
}

func userTitle(user *tg.User) string {
	name := user.FirstName
	if user.LastName != "" {
		if name != "" {
			name += " "
		}
		name += user.LastName
	}
	if name != "" {
		return name
	}
	if user.Username != "" {
		return "@" + user.Username
	}
	return "Unnamed user"
}
