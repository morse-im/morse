package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

func (s *chatService) Topics(ctx context.Context, accountID, peer string, limit int) ([]telegram.Topic, error) {
	database, release, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return telegram.Topics(ctx, s.config(database, accountID), peer, limit)
}

func (s *chatService) TopicHistory(ctx context.Context, accountID, peer string, topicID, limit, beforeID int) ([]ui.Message, error) {
	database, release, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	rows, err := telegram.TopicHistory(ctx, s.config(database, accountID), peer, topicID, limit, beforeID)
	if err != nil {
		return nil, err
	}
	return archivedUIMessages(messageRecords(rows)), nil
}

func (s *chatService) SendTopic(ctx context.Context, accountID, peer, text string, topicID int) error {
	return s.action(ctx, accountID, func(cfg telegram.Config) error {
		return telegram.SendTopic(ctx, cfg, peer, text, topicID)
	})
}
