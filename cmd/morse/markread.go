package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
)

func (s *chatService) MarkRead(ctx context.Context, account, peer string) error {
	return s.action(ctx, account, func(cfg telegram.Config) error { return telegram.MarkRead(ctx, cfg, peer) })
}
