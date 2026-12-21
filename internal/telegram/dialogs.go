package telegram

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

// Dialog is one Telegram dialog with a peer reference usable by the CLI and
// the local UI. Peer is empty when the current resolver cannot address it.
type Dialog struct {
	Cursor         string
	ID             int64
	Peer           string
	Title          string
	Kind           string
	Unread         int
	ReadInboxMaxID int
}

// Message is one Telegram message in a conversation.
type Message struct {
	Media    MediaInfo
	Document string
	ID       int
	Out      bool
	Author   string
	Text     string
	Date     time.Time
}

// Dialogs returns recent dialogs for an authenticated account.
func Dialogs(ctx context.Context, cfg Config, limit int) ([]Dialog, error) {
	return DialogsAfter(ctx, cfg, limit, "")
}

// DialogsAfter continues from the last row's cursor, or starts with pinned dialogs.
func DialogsAfter(ctx context.Context, cfg Config, limit int, after string) ([]Dialog, error) {
	if limit < 1 || limit > 100 {
		return nil, errors.New("telegram: chats limit must be between 1 and 100")
	}
	var result []Dialog
	err := Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		req, err := dialogRequest(ctx, client, cfg, limit, after)
		if err != nil {
			return err
		}
		response, err := client.MessagesGetDialogs(ctx, req)
		if err != nil {
			return fmt.Errorf("telegram: request dialogs: %w", err)
		}
		result, err = storedDialogs(ctx, cfg, response)
		if n := len(result); n > 0 && result[n-1].Cursor == after && after != "" {
			result[n-1].Cursor = ""
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func storedDialogs(ctx context.Context, cfg Config, response tg.MessagesDialogsClass) ([]Dialog, error) {
	hashes := make(peerHashes)
	dialogs := hashes.dialogs(response)
	for _, dialog := range dialogs {
		ref := dialog.Peer
		hash, ok := hashes[ref]
		if !ok {
			continue
		}
		err := cfg.Store.SetSetting(ctx, peerSetting(cfg.AccountID, ref), strconv.FormatInt(hash, 10))
		if err != nil {
			return nil, fmt.Errorf("telegram: save dialog peer: %w", err)
		}
	}
	return dialogs, nil
}

func dialogList(response tg.MessagesDialogsClass) []Dialog {
	return peerHashes(nil).dialogs(response)
}

func (hashes peerHashes) dialogs(response tg.MessagesDialogsClass) []Dialog {
	dialogs, users, chats := dialogParts(response)
	peers := hashes.index(users, chats)
	result := make([]Dialog, 0, len(dialogs))
	for _, item := range dialogs {
		dialog, ok := item.(*tg.Dialog)
		if !ok {
			continue
		}
		key := dialogPeerKey(dialog.Peer)
		result = append(result, Dialog{
			ID:             key.id,
			Peer:           peers[key].ref,
			Title:          peers[key].title,
			Kind:           key.kind,
			Unread:         dialog.UnreadCount,
			ReadInboxMaxID: dialog.ReadInboxMaxID,
		})
	}
	if len(result) > 0 {
		result[len(result)-1].Cursor = nextDialogCursor(response, peers)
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
		input, err := resolvePeer(ctx, client, peer, cfg)
		if err != nil {
			return err
		}
		messages, err = historyPage(ctx, tg.MessagesGetHistoryRequest{
			Peer: input, Limit: limit, OffsetID: beforeID,
		}, client.MessagesGetHistory)
		return err
	})
	if err != nil {
		return nil, err
	}
	return messages, nil
}

type getHistoryFunc func(context.Context, *tg.MessagesGetHistoryRequest) (tg.MessagesMessagesClass, error)

func historyPage(ctx context.Context, req tg.MessagesGetHistoryRequest, get getHistoryFunc) ([]Message, error) {
	page := &tg.MessagesMessages{Messages: make([]tg.MessageClass, 0, req.Limit)}
	for {
		response, err := get(ctx, &req)
		if err != nil {
			return nil, fmt.Errorf("telegram: get history: %w", err)
		}
		batch, ok := response.AsModified()
		if !ok {
			return messageListItems(page), nil
		}
		items := batch.GetMessages()
		page.Users = append(page.Users, batch.GetUsers()...)
		page.Chats = append(page.Chats, batch.GetChats()...)
		previous := req.OffsetID
		appendHistoryBatch(page, &req, items)
		if len(page.Messages) == req.Limit || len(items) < req.Limit || req.OffsetID == previous {
			return messageListItems(page), nil
		}
	}
}

func appendHistoryBatch(page *tg.MessagesMessages, req *tg.MessagesGetHistoryRequest, items []tg.MessageClass) {
	// Telegram returns newest first. Even hidden rows advance the cursor.
	for _, item := range items {
		id := item.GetID()
		if id <= 0 || (req.OffsetID != 0 && id >= req.OffsetID) {
			continue
		}
		req.OffsetID = id
		if _, ok := item.(*tg.Message); !ok {
			continue
		}
		page.Messages = append(page.Messages, item)
		if len(page.Messages) == req.Limit {
			break
		}
	}
}

func messageListItems(response tg.MessagesMessagesClass) []Message {
	batch, ok := response.AsModified()
	if !ok {
		return nil
	}
	items := batch.GetMessages()
	authors := historyAuthors(batch)
	messages := make([]Message, 0, len(items))
	for _, item := range slices.Backward(items) {
		message, ok := item.(*tg.Message)
		if !ok {
			continue
		}
		messages = append(messages, Message{
			ID:     message.ID,
			Out:    message.Out,
			Author: authors.name(message),
			Media:  mediaInfo(message.Media), Document: DownloadName(message),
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
