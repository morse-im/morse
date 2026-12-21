package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/voice"
)

func (s *chatService) SendVoiceNote(ctx context.Context, account, peer string, note voice.Note) error {
	return s.action(ctx, account, func(cfg telegram.Config) error { return telegram.SendVoiceNote(ctx, cfg, peer, note) })
}
