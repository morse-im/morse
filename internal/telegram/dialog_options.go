package telegram

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

// DialogOption returns the current pin and mute flags for status, or applies an explicit change.
func DialogOption(ctx context.Context, cfg Config, peer, action string) (bool, bool, error) {
	var pinned, muted bool
	err := Run(ctx, cfg, func(ctx context.Context, api *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, api, strings.TrimSpace(peer), cfg)
		if err != nil {
			return err
		}
		pinned, muted, err = dialogOption(ctx, api, input, action)
		return err
	})
	return pinned, muted, err
}

func dialogOption(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, action string) (bool, bool, error) {
	dialog := &tg.InputDialogPeer{Peer: peer}
	var accepted bool
	var err error
	switch action {
	case "status":
		return dialogStatus(ctx, api, dialog)
	case "pin", "unpin":
		accepted, err = api.MessagesToggleDialogPin(ctx, &tg.MessagesToggleDialogPinRequest{Peer: dialog, Pinned: action == "pin"})
	case "mute", "unmute":
		req := &tg.AccountUpdateNotifySettingsRequest{Peer: &tg.InputNotifyPeer{Peer: peer}}
		until := 0
		if action == "mute" {
			until = math.MaxInt32
		}
		// Explicit zero clears the mute. An omitted field leaves it unchanged.
		req.Settings.SetMuteUntil(until)
		accepted, err = api.AccountUpdateNotifySettings(ctx, req)
	default:
		return false, false, errors.New("telegram: unknown dialog option")
	}
	if err == nil && !accepted {
		err = errors.New("telegram: dialog change rejected")
	}
	return false, false, err
}

func dialogStatus(ctx context.Context, api *tg.Client, peer tg.InputDialogPeerClass) (bool, bool, error) {
	result, err := api.MessagesGetPeerDialogs(ctx, []tg.InputDialogPeerClass{peer})
	if err != nil {
		return false, false, err
	}
	for _, item := range result.Dialogs {
		if d, ok := item.(*tg.Dialog); ok {
			return d.Pinned, int64(d.NotifySettings.MuteUntil) > time.Now().Unix(), nil
		}
	}
	return false, false, errors.New("telegram: dialog not found")
}
