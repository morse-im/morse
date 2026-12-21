package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
)

func (s *chatService) action(ctx context.Context, account string, run func(telegram.Config) error) error {
	database, release, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer release()
	err = run(s.config(database, account))
	if err != nil {
		return err
	}
	touchAccount(ctx, database, account)
	return nil
}

func (s *chatService) Edit(ctx context.Context, account, peer string, id int, text string) error {
	return s.action(ctx, account, func(cfg telegram.Config) error { return telegram.Edit(ctx, cfg, peer, id, text) })
}

func (s *chatService) Delete(ctx context.Context, account, peer string, id int, revoke bool) error {
	return s.action(ctx, account, func(cfg telegram.Config) error { return telegram.Delete(ctx, cfg, peer, id, revoke) })
}

func (s *chatService) Forward(ctx context.Context, account, peer string, id int, target string) error {
	return s.action(ctx, account, func(cfg telegram.Config) error { return telegram.Forward(ctx, cfg, peer, id, target) })
}

func (s *chatService) React(ctx context.Context, account, peer string, id int, emoji string) error {
	return s.action(ctx, account, func(cfg telegram.Config) error { return telegram.React(ctx, cfg, peer, id, emoji) })
}
