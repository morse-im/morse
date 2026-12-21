package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
)

func (s *chatService) DialogOption(ctx context.Context, account, peer, action string) (bool, bool, error) {
	var pinned, muted bool
	err := s.action(ctx, account, func(cfg telegram.Config) error {
		var err error
		pinned, muted, err = telegram.DialogOption(ctx, cfg, peer, action)
		return err
	})
	return pinned, muted, err
}
