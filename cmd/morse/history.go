package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/morse-im/morse/internal/telegram"
)

func validateHistoryLimit(limit int) error {
	if limit < 1 || limit > 100 {
		return errors.New("history: limit must be between 1 and 100")
	}
	return nil
}

func handleHistory(args []string) bool {
	if len(args) == 0 || args[0] != "history" {
		return false
	}
	err := runHistory(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
	return true
}

func runHistory(args []string) error {
	flags := flag.NewFlagSet("morse history", flag.ExitOnError)
	accountID := flags.String("account", "default", "account identifier")
	databasePath := flags.String("db", "data/morse.db", "encrypted archive path")
	peer := flags.String("peer", "", "peer: @username or me")
	limit := flags.Int("limit", 20, "number of messages (1-100)")
	err := flags.Parse(args)
	if err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New("unexpected positional arguments; use -peer")
	}
	if *peer == "" {
		return errors.New("-peer is required")
	}
	limitErr := validateHistoryLimit(*limit)
	if limitErr != nil {
		return limitErr
	}
	credentials, err := readCredentials()
	if err != nil {
		return err
	}
	database, err := openExistingArchive(*databasePath, credentials.Key)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	transcript, err := telegram.History(ctx, telegram.Config{
		APIID:      credentials.APIID,
		APIHash:    credentials.APIHash,
		AccountID:  *accountID,
		Store:      database,
		AppVersion: version,
	}, *peer, *limit)
	if err != nil {
		return err
	}
	fmt.Print(transcript)
	touchAccount(ctx, database, *accountID)
	return nil
}
