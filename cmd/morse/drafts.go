package main

import (
	"context"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/ui"
)

func (s *chatService) LoadDraft(ctx context.Context, accountID, peer string) (ui.Draft, error) {
	db, done, err := s.open(ctx)
	if err != nil {
		return ui.Draft{}, err
	}
	defer done()
	d, err := db.LoadDraft(ctx, accountID, peer)
	return ui.Draft(d), err
}

func (s *chatService) SaveDraft(ctx context.Context, accountID, peer string, d ui.Draft) error {
	db, done, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer done()
	return db.SaveDraft(ctx, accountID, peer, store.Draft(d))
}
