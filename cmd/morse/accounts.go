package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/morse-im/morse/internal/logging"
	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/telegram"
	"github.com/morse-im/morse/internal/ui"
)

func loadUIAccounts() ([]ui.Account, error) {
	key, err := readKey()
	if err != nil {
		return nil, err
	}
	database, err := openExistingArchive("data/morse.db", key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = database.Close() }()
	accounts, err := database.ListAccounts(context.Background())
	if err != nil {
		return nil, err
	}
	result := make([]ui.Account, 0, len(accounts))
	for _, account := range accounts {
		result = append(result, ui.Account{
			ID:          account.ID,
			DisplayName: account.DisplayName,
			Username:    account.Username,
			LastUsed:    formatLastUsed(account.LastUsedAt),
		})
	}
	return result, nil
}

//nolint:ireturn // the UI boundary is deliberately an interface.
func loadUIServices() ([]ui.Account, ui.ChatService, error, error) {
	accounts, accountErr := loadUIAccounts()
	chats, chatErr := newChatService()
	if chatErr != nil {
		return accounts, nil, accountErr, chatErr
	}
	return accounts, chats, accountErr, chatErr
}

func logUIServiceErrors(logger *logging.Logger, accountErr, chatErr error) {
	if accountErr != nil {
		logger.Warn().Err(accountErr).Msg("account switcher unavailable")
	}
	if chatErr != nil {
		logger.Warn().Err(chatErr).Msg("chat service unavailable")
	}
}

func formatLastUsed(value string) string {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return value
	}
	return parsed.Local().Format("2006-01-02 15:04") //nolint:gosmopolitan // user-facing local time.
}

func openExistingArchive(path string, key []byte) (*store.Store, error) {
	return openExistingArchiveContext(context.Background(), path, key)
}

func openExistingArchiveContext(ctx context.Context, path string, key []byte) (*store.Store, error) {
	_, statErr := os.Stat(path)
	if statErr != nil {
		return nil, fmt.Errorf("archive %s is not available: %w", path, statErr)
	}
	return openArchiveContext(ctx, path, key)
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
		fmt.Printf("%s\t%s\tlast used %s\n", telegram.SanitizeLine(account.ID), name, formatLastUsed(account.LastUsedAt))
	}
	return nil
}
