package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/telegram"
)

func openExistingArchive(path string, key []byte) (*store.Store, error) {
	_, statErr := os.Stat(path)
	if statErr != nil {
		return nil, fmt.Errorf("archive %s is not available: %w", path, statErr)
	}
	return openArchive(path, key)
}

func touchAccount(ctx context.Context, database *store.Store, accountID string) {
	_ = database.TouchAccount(ctx, accountID)
}

func handleAccounts(args []string) bool {
	if len(args) == 0 || args[0] != "accounts" {
		return false
	}
	err := runAccounts(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
	return true
}

func runAccounts(args []string) error {
	flags := flag.NewFlagSet("morse accounts", flag.ExitOnError)
	databasePath := flags.String("db", "data/morse.db", "encrypted archive path")
	err := flags.Parse(args)
	if err != nil {
		return err
	}
	err = rejectExtraArgs(flags)
	if err != nil {
		return err
	}
	key, err := readKey()
	if err != nil {
		return err
	}
	database, err := openExistingArchive(*databasePath, key)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	accounts, err := database.ListAccounts(context.Background())
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		fmt.Println("No accounts. Run morse login first.")
		return nil
	}
	for _, account := range accounts {
		name := telegram.SanitizeLine(account.DisplayName)
		if account.Username != "" {
			name += " (@" + telegram.SanitizeLine(account.Username) + ")"
		}
		lastUsed := account.LastUsedAt
		parsed, parseErr := time.Parse(time.RFC3339Nano, account.LastUsedAt)
		if parseErr == nil {
			lastUsed = parsed.Local().Format("2006-01-02 15:04") //nolint:gosmopolitan // local time is what the user expects here.
		}
		fmt.Printf("%s\t%s\tlast used %s\n", telegram.SanitizeLine(account.ID), name, lastUsed)
	}
	return nil
}
