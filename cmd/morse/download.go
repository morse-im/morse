package main

import (
	"context"
	"io"

	"github.com/morse-im/morse/internal/telegram"
)

func (s *chatService) Download(ctx context.Context, account, peer string, id int, start func(string, int64) io.Writer) error {
	database, closeDatabase, err := s.open(ctx)
	if err != nil {
		return err
	}
	defer closeDatabase()
	return telegram.Download(ctx, s.config(database, account), peer, id, start)
}
