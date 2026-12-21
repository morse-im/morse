package main

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

type chatService struct {
	credentials

	dbPath  string
	mu      sync.Mutex
	archive *store.Store
	pool    telegram.Pool
	closed  bool
	active  sync.WaitGroup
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
	return s.MoreDialogs(ctx, accountID, "")
}

func (s *chatService) MoreDialogs(ctx context.Context, accountID, after string) ([]ui.Chat, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer closeDatabase()
	dialogs, err := telegram.DialogsAfter(ctx, s.config(database, accountID), 50, after)
	if err != nil {
		if after != "" {
			return nil, err
		}
		archived, archiveErr := database.ArchivedChats(ctx, accountID)
		if archiveErr != nil || len(archived) == 0 {
			return nil, err
		}
		return archivedUIChats(archived), nil
	}
	_ = database.SaveChats(ctx, accountID, chatRecords(dialogs))
	result := make([]ui.Chat, 0, len(dialogs))
	for _, dialog := range dialogs {
		result = append(result, ui.Chat{
			Cursor: dialog.Cursor,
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
	s.pool.Forget(accountID)
	err = database.RemoveAccount(ctx, accountID)
	if err != nil {
		s.pool.Restore(accountID)
	}
	return err
}

func (s *chatService) SignOut(ctx context.Context, accountID string) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	err = telegram.LogOut(ctx, s.config(database, accountID))
	if err != nil {
		return err
	}
	s.pool.Forget(accountID)
	err = database.RemoveAccount(ctx, accountID)
	if err != nil {
		s.pool.Restore(accountID)
	}
	return err
}

func (s *chatService) Speech(ctx context.Context, accountID string) (ui.SpeechSettings, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return ui.SpeechSettings{}, err
	}
	defer closeDatabase()
	settings, err := database.Speech(ctx, accountID)
	if err != nil {
		return ui.SpeechSettings{}, err
	}
	return ui.SpeechSettings{AutoRead: settings.AutoRead, MutedPeers: slices.Clone(settings.MutedPeers)}, nil
}

func (s *chatService) SaveSpeech(ctx context.Context, accountID string, settings ui.SpeechSettings) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	return database.SaveSpeech(ctx, accountID, store.SpeechSettings{AutoRead: settings.AutoRead, MutedPeers: settings.MutedPeers})
}

func (s *chatService) MessageEdits(ctx context.Context, accountID, peer string, id int) ([]ui.MessageEdit, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer closeDatabase()
	rows, err := database.MessageEdits(ctx, accountID, strings.TrimSpace(peer), id, 100)
	if err != nil {
		return nil, err
	}
	edits := make([]ui.MessageEdit, 0, len(rows))
	for _, row := range rows {
		edits = append(edits, ui.MessageEdit{
			Text: row.Text,
			Date: row.RecordedAt.Local().Format("2006-01-02 15:04"), //nolint:gosmopolitan // user-facing local time.
		})
	}
	return edits, nil
}

func (s *chatService) Privacy(ctx context.Context, accountID string) (ui.PrivacySettings, error) {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return ui.PrivacySettings{}, err
	}
	defer closeDatabase()
	settings, err := database.Privacy(ctx, accountID)
	if err != nil {
		return ui.PrivacySettings{}, err
	}
	return ui.PrivacySettings{GhostMode: settings.GhostMode}, nil
}

func (s *chatService) SavePrivacy(ctx context.Context, accountID string, settings ui.PrivacySettings) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	return database.SavePrivacy(ctx, accountID, store.PrivacySettings{GhostMode: settings.GhostMode})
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
			Text: message.Text, Author: message.Author, Attachment: attachmentLabel(message.Media), Downloadable: message.Document != "", Voice: message.Media.Voice && message.Document != "",
			Day:  message.Date.Local().Format(time.DateOnly), //nolint:gosmopolitan // local calendar day.
			Date: message.Date.Local().Format("15:04"),       //nolint:gosmopolitan // user-facing local time.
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

func (s *chatService) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.pool.Close()
	s.active.Wait()
	if s.archive != nil {
		return s.archive.Close()
	}
	return nil
}

func (s *chatService) send(ctx context.Context, accountID, peer, text string, replyToID int) error {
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
	err = telegram.SendReplyOptions(ctx, s.config(database, accountID), peer, text, replyToID, options)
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
	messages, err := telegram.MessagesBefore(ctx, s.config(database, accountID), peer, limit, beforeID)
	if err != nil {
		return archivedHistory(ctx, database, accountID, peer, limit, beforeID, err)
	}
	_ = database.SaveMessages(ctx, accountID, peer, messageRecords(messages))
	result := liveUIMessages(messages)
	deleted, deletedErr := database.DeletedMessagesBefore(ctx, accountID, peer, limit, beforeID)
	if deletedErr == nil {
		result = mergeDeletedMessages(result, deleted, beforeID)
	}
	return result, nil
}

func archivedHistory(ctx context.Context, database *store.Store, accountID, peer string, limit, beforeID int, remoteErr error) ([]ui.Message, error) {
	archived, err := database.ArchivedMessagesBefore(ctx, accountID, peer, limit, beforeID)
	if err != nil {
		return nil, remoteErr
	}
	deleted, err := database.DeletedMessagesBefore(ctx, accountID, peer, limit, beforeID)
	if err != nil || (len(archived) == 0 && len(deleted) == 0) {
		return nil, remoteErr
	}
	return mergeDeletedMessages(archivedUIMessages(archived), deleted, beforeID), nil
}

func liveUIMessages(messages []telegram.Message) []ui.Message {
	result := make([]ui.Message, 0, len(messages))
	for _, message := range messages {
		result = append(result, ui.Message{
			ID:   message.ID,
			Out:  message.Out,
			Text: message.Text, Author: message.Author, Attachment: attachmentLabel(message.Media), Downloadable: message.Document != "", Voice: message.Media.Voice && message.Document != "",
			Day:  message.Date.Local().Format(time.DateOnly), //nolint:gosmopolitan // local calendar day.
			Date: message.Date.Local().Format("15:04"),       //nolint:gosmopolitan // user-facing local time.
		})
	}
	return result
}

func mergeDeletedMessages(messages []ui.Message, deleted []store.MessageRecord, beforeID int) []ui.Message {
	if len(deleted) == 0 {
		return messages
	}
	seen := make(map[int]bool, len(messages))
	minID := 0
	if len(messages) > 0 {
		minID = messages[0].ID
	}
	for _, message := range messages {
		seen[message.ID] = true
	}
	for _, row := range deleted {
		if !includeDeletedMessage(row, seen, minID, beforeID) {
			continue
		}
		messages = append(messages, archivedUIMessage(row))
		seen[row.ID] = true
	}
	slices.SortFunc(messages, func(a, b ui.Message) int { return cmp.Compare(a.ID, b.ID) })
	return messages
}

func includeDeletedMessage(row store.MessageRecord, seen map[int]bool, minID, beforeID int) bool {
	if !row.Deleted || seen[row.ID] {
		return false
	}
	if minID > 0 && row.ID < minID {
		return false
	}
	return beforeID == 0 || row.ID < beforeID
}

func chatRecords(dialogs []telegram.Dialog) []store.ChatRecord {
	records := make([]store.ChatRecord, 0, len(dialogs))
	now := time.Now()
	for _, dialog := range dialogs {
		if dialog.Peer == "" {
			continue
		}
		records = append(records, store.ChatRecord{
			Peer: dialog.Peer, Title: dialog.Title, Kind: dialog.Kind,
			Unread: dialog.Unread, UpdatedAt: now,
		})
	}
	return records
}

func archivedUIChats(chats []store.ChatRecord) []ui.Chat {
	result := make([]ui.Chat, 0, len(chats))
	for _, chat := range chats {
		result = append(result, ui.Chat{
			Peer: chat.Peer, Title: chat.Title, Kind: chat.Kind, Unread: chat.Unread,
		})
	}
	return result
}

func messageRecords(messages []telegram.Message) []store.MessageRecord {
	records := make([]store.MessageRecord, 0, len(messages))
	for _, message := range messages {
		records = append(records, store.MessageRecord{
			ID: message.ID, Out: message.Out, Text: message.Text, Date: message.Date,
		})
	}
	return records
}

func archivedUIMessages(messages []store.MessageRecord) []ui.Message {
	result := make([]ui.Message, 0, len(messages))
	for _, message := range messages {
		result = append(result, archivedUIMessage(message))
	}
	return result
}

func archivedUIMessage(message store.MessageRecord) ui.Message {
	return ui.Message{
		ID: message.ID, Out: message.Out, Text: message.Text, Deleted: message.Deleted,
		Day:  message.Date.Local().Format(time.DateOnly), //nolint:gosmopolitan // local calendar day.
		Date: message.Date.Local().Format("15:04"),       //nolint:gosmopolitan // user-facing local time.
	}
}

func (s *chatService) open(ctx context.Context) (*store.Store, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, nil, errors.New("chat service: closed")
	}
	if s.Key == nil {
		return nil, nil, errors.New("chat service: archive key is missing")
	}
	if s.archive == nil {
		database, err := openExistingArchiveContext(ctx, s.dbPath, s.Key)
		if err != nil {
			return nil, nil, err
		}
		s.archive = database
	}
	s.active.Add(1)
	return s.archive, s.active.Done, nil
}

func (s *chatService) config(database *store.Store, accountID string) telegram.Config {
	return telegram.Config{
		Pool:       &s.pool,
		APIID:      s.APIID,
		APIHash:    s.APIHash,
		AccountID:  accountID,
		Store:      database,
		AppVersion: version,
	}
}
