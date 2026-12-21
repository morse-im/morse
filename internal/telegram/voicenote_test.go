package telegram

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/voice"
)

type voiceRPC struct {
	data    []byte
	sent    *tg.MessagesSendMediaRequest
	failure error
}

func (r *voiceRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	switch req := in.(type) {
	case *tg.UploadSaveFilePartRequest:
		r.data = bytes.Clone(req.Bytes)
		box, ok := out.(*tg.BoolBox)
		if !ok {
			return errors.New("expected BoolBox response")
		}
		box.Bool = &tg.BoolTrue{}
		return r.failure
	case *tg.MessagesSendMediaRequest:
		r.sent = req
		box, ok := out.(*tg.UpdatesBox)
		if !ok {
			return errors.New("expected UpdatesBox response")
		}
		box.Updates = &tg.Updates{}
		return nil
	}
	return errors.New("unexpected RPC")
}

func TestVoiceNoteUpload(t *testing.T) {
	rpc := &voiceRPC{}
	peer := &tg.InputPeerSelf{}
	note := voice.Note{Ogg: []byte("OggS test"), Seconds: 3}
	err := uploadVoiceNote(t.Context(), tg.NewClient(rpc), peer, note)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(rpc.data, note.Ogg) || rpc.sent == nil || rpc.sent.Peer != peer || rpc.sent.RandomID == 0 {
		t.Fatal("wrong upload or destination")
	}
	media, ok := rpc.sent.Media.(*tg.InputMediaUploadedDocument)
	if !ok || len(media.Attributes) == 0 {
		t.Fatalf("invalid voice media: %+v", rpc.sent.Media)
	}
	audio, ok := media.Attributes[0].(*tg.DocumentAttributeAudio)
	if !ok || media.MimeType != "audio/ogg" || media.File == nil || !audio.Voice || audio.Duration != 3 {
		t.Fatal("missing voice metadata")
	}
	rpc.sent = nil
	rpc.failure = context.Canceled
	err = uploadVoiceNote(t.Context(), tg.NewClient(rpc), peer, note)
	if err == nil || rpc.sent != nil {
		t.Fatal("sent despite failed upload")
	}
}
