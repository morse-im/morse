package main

import (
	"context"
	"io"

	"github.com/morse-im/morse/internal/telegram"
)

func (s *chatService) SendDocument(ctx context.Context, account, peer, name string, size int64, body io.Reader, progress func(int64)) error {
	return s.action(ctx, account, func(cfg telegram.Config) error {
		return telegram.SendDocument(ctx, cfg, peer, name, size, body, progress)
	})
}
