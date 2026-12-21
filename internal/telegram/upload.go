package telegram

import (
	"context"
	"fmt"
	"io"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
)

// SendDocument streams a file to the selected dialog. Progress reports acknowledged bytes.
func SendDocument(ctx context.Context, cfg Config, peer, name string, size int64, body io.Reader, progress func(int64)) error {
	return Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer, cfg)
		if err != nil {
			return err
		}
		return uploadDocument(ctx, client, input, name, size, body, progress)
	})
}

type uploadProgress func(int64)

func (p uploadProgress) Chunk(ctx context.Context, state uploader.ProgressState) error {
	if p != nil {
		p(state.Uploaded)
	}
	return ctx.Err()
}

func uploadDocument(ctx context.Context, client *tg.Client, peer tg.InputPeerClass, name string, size int64, body io.Reader, progress func(int64)) error {
	source := &io.LimitedReader{R: body, N: size}
	file, err := uploader.NewUploader(client).WithProgress(uploadProgress(progress)).Upload(ctx, uploader.NewUpload(name, source, size))
	if err != nil {
		return fmt.Errorf("telegram: upload document: %w", err)
	}
	if source.N != 0 {
		return io.ErrUnexpectedEOF
	}
	err = ctx.Err()
	if err != nil {
		return err
	}
	id, err := randomID()
	if err != nil {
		return fmt.Errorf("telegram: generate random id: %w", err)
	}
	_, err = client.MessagesSendMedia(ctx, &tg.MessagesSendMediaRequest{Peer: peer, RandomID: id, Media: &tg.InputMediaUploadedDocument{
		File: file, ForceFile: true, MimeType: "application/octet-stream",
		Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: name}},
	}})
	if err != nil {
		return fmt.Errorf("telegram: send document: %w", err)
	}
	return nil
}
