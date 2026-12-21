package telegram

import (
	"context"
	"math"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

type optionRPC struct {
	last     bin.Encoder
	accepted bool
	dialogs  []tg.DialogClass
}

func (r *optionRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	r.last = in
	switch box := out.(type) {
	case *tg.MessagesPeerDialogs:
		box.Dialogs = r.dialogs
	case *tg.BoolBox:
		box.Bool = &tg.BoolFalse{}
		if r.accepted {
			box.Bool = &tg.BoolTrue{}
		}
	}
	return nil
}

func TestDialogOptions(t *testing.T) {
	const (
		pinAction  = "pin"
		muteAction = "mute"
	)
	peer := &tg.InputPeerChat{ChatID: 42}
	r := &optionRPC{accepted: true}
	api := tg.NewClient(r)
	for _, action := range []string{pinAction, "unpin", muteAction, "unmute"} {
		_, _, err := dialogOption(t.Context(), api, peer, action)
		if err != nil {
			t.Fatal(err)
		}
		switch action {
		case pinAction, "unpin":
			req, ok := r.last.(*tg.MessagesToggleDialogPinRequest)
			if !ok || req.Pinned != (action == pinAction) {
				t.Fatal(action)
			}
			dialog, ok := req.Peer.(*tg.InputDialogPeer)
			if !ok || dialog.Peer != peer {
				t.Fatal(action)
			}
		default:
			req, ok := r.last.(*tg.AccountUpdateNotifySettingsRequest)
			if !ok {
				t.Fatal(action)
			}
			notify, ok := req.Peer.(*tg.InputNotifyPeer)
			until, set := req.Settings.GetMuteUntil()
			want := 0
			if action == muteAction {
				want = math.MaxInt32
			}
			if !ok || notify.Peer != peer || !set || until != want {
				t.Fatal(action)
			}
		}
	}
	r.accepted = false
	for _, action := range []string{pinAction, muteAction, "status", "bad"} {
		_, _, err := dialogOption(t.Context(), api, peer, action)
		if err == nil {
			t.Fatal(action)
		}
	}
	d := &tg.Dialog{Pinned: true}
	r.dialogs = []tg.DialogClass{d}
	for _, until := range []int{math.MaxInt32, 1} {
		d.NotifySettings.SetMuteUntil(until)
		pin, mute, err := dialogOption(t.Context(), api, peer, "status")
		if err != nil || !pin || mute != (until > 1) {
			t.Fatal(pin, mute, err)
		}
	}
}
