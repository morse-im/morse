package main

import (
	"context"
	"errors"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

type chatService struct {
	credentials

	dbPath string
}

func newChatService() (*chatService, error) {
	credentials, err := readCredentials()
	if err != nil {
		return nil, err
	}
	return &chatService{
		credentials: credentials,
		dbPath:      "data/morse.db",
	}, nil
}

func (s *chatService) Dialogs(ctx context.Context, accountID string) ([]ui.Chat, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer closeDatabase()
	dialogs, err := telegram.Dialogs(ctx, s.config(database, accountID), 50)
	if err != nil {
		return nil, err
	}
	result := make([]ui.Chat, 0, len(dialogs))
	for _, dialog := range dialogs {
		result = append(result, ui.Chat{
			Peer:   dialog.Peer,
			Title:  dialog.Title,
			Kind:   dialog.Kind,
			Unread: dialog.Unread,
		})
	}
	return result, nil
}

func (s *chatService) History(ctx context.Context, accountID, peer string, limit int) ([]ui.Message, error) {
	return s.history(ctx, nil, accountID, peer, limit, 0)
}

func (s *chatService) RemoveAccount(ctx context.Context, accountID string) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	return database.RemoveAccount(ctx, accountID)
}

func (s *chatService) Watch(ctx context.Context, accountID, peer string, deliver func(context.Context, ui.Message)) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	return telegram.WatchPeer(ctx, s.config(database, accountID), peer, func(ctx context.Context, message telegram.Message) {
		deliver(ctx, ui.Message{
			ID:   message.ID,
			Out:  message.Out,
			Text: message.Text,
			Date: message.Date.Local().Format("15:04"), //nolint:gosmopolitan // user-facing local time.
		})
	})
}

func (s *chatService) HistoryBefore(ctx context.Context, accountID, peer string, limit, beforeID int) ([]ui.Message, error) {
	return s.history(ctx, nil, accountID, peer, limit, beforeID)
}

func (s *chatService) Send(ctx context.Context, accountID, peer, text string) error {
	return s.send(ctx, accountID, peer, text, 0)
}

func (s *chatService) Reply(ctx context.Context, accountID, peer, text string, replyToID int) error {
	return s.send(ctx, accountID, peer, text, replyToID)
}

func (s *chatService) send(ctx context.Context, accountID, peer, text string, replyToID int) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	err = telegram.SendReply(ctx, s.config(database, accountID), peer, text, replyToID)
	if err != nil {
		return err
	}
	touchAccount(ctx, database, accountID)
	return nil
}

func (s *chatService) history(ctx context.Context, database *store.Store, accountID, peer string, limit, beforeID int) ([]ui.Message, error) {
	var closeDatabase func()
	var err error
	if database == nil {
		database, closeDatabase, err = s.open(ctx)
		if err != nil {
			return nil, err
		}
		defer closeDatabase()
	}
	var messages []telegram.Message
	if beforeID > 0 {
		messages, err = telegram.MessagesBefore(ctx, s.config(database, accountID), peer, limit, beforeID)
	} else {
		messages, err = telegram.Messages(ctx, s.config(database, accountID), peer, limit)
	}
	if err != nil {
		return nil, err
	}
	result := make([]ui.Message, 0, len(messages))
	for _, message := range messages {
		result = append(result, ui.Message{
			ID:   message.ID,
			Out:  message.Out,
			Text: message.Text,
			Date: message.Date.Local().Format("15:04"), //nolint:gosmopolitan // user-facing local time.
		})
	}
	return result, nil
}

func (s *chatService) open(ctx context.Context) (*store.Store, func(), error) {
	if s.Key == nil {
		return nil, nil, errors.New("chat service: archive key is missing")
	}
	database, err := openExistingArchiveContext(ctx, s.dbPath, s.Key)
	if err != nil {
		return nil, nil, err
	}
	return database, func() { _ = database.Close() }, nil
}

func (s *chatService) config(database *store.Store, accountID string) telegram.Config {
	return telegram.Config{
		APIID:      s.APIID,
		APIHash:    s.APIHash,
		AccountID:  accountID,
		Store:      database,
		AppVersion: version,
	}
}
