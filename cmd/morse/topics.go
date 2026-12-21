package main

import (
	"context"

	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

func (s *chatService) Topics(ctx context.Context, accountID, peer string, limit int) ([]ui.Topic, error) {
	database, release, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	rows, err := telegram.Topics(ctx, s.config(database, accountID), peer, limit)
	if err != nil {
		return nil, err
	}
	topics := make([]ui.Topic, 0, len(rows))
	for _, row := range rows {
		topics = append(topics, ui.Topic{ID: row.ID, Title: row.Title, Unread: row.Unread, Closed: row.Closed, Pinned: row.Pinned, Hidden: row.Hidden})
	}
	return topics, nil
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
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	privacy, err := database.Privacy(ctx, accountID)
	if err != nil {
		return err
	}
	options := telegram.SendOptions{Silent: privacy.GhostMode}
	return telegram.SendTopicOptions(ctx, s.config(database, accountID), peer, text, topicID, options)
}
