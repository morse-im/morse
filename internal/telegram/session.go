package telegram

import (
	"context"
	"errors"

	"github.com/gotd/td/session"
	"github.com/morse-im/morse/internal/store"
)

type encryptedStorage struct {
	store     *store.Store
	accountID string
}

func newEncryptedStorage(database *store.Store, accountID string) *encryptedStorage {
	return &encryptedStorage{store: database, accountID: accountID}
}

func (s *encryptedStorage) LoadSession(ctx context.Context) ([]byte, error) {
	data, err := s.store.LoadSession(ctx, s.accountID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, session.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (s *encryptedStorage) StoreSession(ctx context.Context, data []byte) error {
	if len(data) == 0 {
		return s.store.DeleteSession(ctx, s.accountID)
	}
	return s.store.SaveSession(ctx, s.accountID, data)
}
