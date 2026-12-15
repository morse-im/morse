package telegram

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/gotd/td/tg"
)

// Telegram can reuse a message ID in different channels. Match both identifiers.
func dialogDate(messages []tg.MessageClass, key peerKey, id int) int {
	for _, item := range messages {
		msg, ok := item.AsNotEmpty()
		if ok && msg.GetID() == id && dialogPeerKey(msg.GetPeerID()) == key {
			return msg.GetDate()
		}
	}
	return 0
}

func nextDialogCursor(response tg.MessagesDialogsClass, peers map[peerKey]dialogInfo) string {
	page, ok := response.(*tg.MessagesDialogsSlice)
	if !ok || page.Count <= len(page.Dialogs) {
		return ""
	}
	for _, item := range slices.Backward(page.Dialogs) {
		dialog, ok := item.(*tg.Dialog)
		if !ok || dialog.Pinned || dialog.TopMessage <= 0 {
			continue
		}
		key := dialogPeerKey(dialog.Peer)
		date := dialogDate(page.Messages, key, dialog.TopMessage)
		if ref := peers[key].ref; date > 0 && ref != "" {
			raw := fmt.Sprintf("%d:%d:%s", date, dialog.TopMessage, ref)
			return base64.RawURLEncoding.EncodeToString([]byte(raw))
		}
	}
	return ""
}

var cursorPattern = regexp.MustCompile("^([1-9][0-9]*):([1-9][0-9]*):(me|@[A-Za-z0-9_]+|(?:user|channel|chat):[1-9][0-9]*)$")

func dialogRequest(ctx context.Context, client *tg.Client, cfg Config, limit int, after string) (*tg.MessagesGetDialogsRequest, error) {
	req := &tg.MessagesGetDialogsRequest{Limit: limit, OffsetPeer: &tg.InputPeerEmpty{}}
	if after == "" {
		return req, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(after)
	parts := cursorPattern.FindSubmatch(raw)
	if err != nil || parts == nil {
		return nil, errors.New("telegram: invalid dialog cursor")
	}
	date, dateErr := strconv.ParseInt(string(parts[1]), 10, 32)
	id, idErr := strconv.ParseInt(string(parts[2]), 10, 32)
	if dateErr != nil || idErr != nil {
		return nil, errors.New("telegram: dialog cursor out of range")
	}
	peer, err := resolvePeer(ctx, client, string(parts[3]), cfg)
	if err != nil {
		return nil, err
	}
	req.ExcludePinned = true
	req.OffsetPeer = peer
	req.OffsetID = int(id)
	req.OffsetDate = int(date)
	return req, nil
}
