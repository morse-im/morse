package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/voice"
)

// SendVoiceNote resolves the destination before uploading the encoded recording.
func SendVoiceNote(ctx context.Context, cfg Config, peer string, note voice.Note) error {
	peer = strings.TrimSpace(peer)
	if peer == "" || len(note.Ogg) == 0 || note.Seconds <= 0 {
		return errors.New("telegram: missing voice note or destination")
	}
	return Run(ctx, cfg, func(ctx context.Context, api *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, api, peer, cfg)
		if err != nil {
			return err
		}
		return uploadVoiceNote(ctx, api, input, note)
	})
}

func uploadVoiceNote(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, note voice.Note) error {
	id, err := randomID()
	if err != nil {
		return fmt.Errorf("telegram: generate voice note id: %w", err)
	}
	file, err := uploader.NewUploader(api).FromBytes(ctx, "voice.ogg", note.Ogg)
	if err != nil {
		return fmt.Errorf("telegram: upload voice note: %w", err)
	}
	media := &tg.InputMediaUploadedDocument{File: file, MimeType: "audio/ogg", Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeAudio{Voice: true, Duration: note.Seconds}}}
	_, err = api.MessagesSendMedia(ctx, &tg.MessagesSendMediaRequest{Peer: peer, Media: media, RandomID: id})
	if err != nil {
		return fmt.Errorf("telegram: send voice note: %w", err)
	}
	return nil
}
