package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/morse-im/morse/internal/store"
	"github.com/morse-im/morse/internal/telegram"
)

func runLogin(args []string) error {
	flags := flag.NewFlagSet("morse login", flag.ExitOnError)
	accountID := flags.String("account", "default", "account identifier used by the encrypted archive")
	databasePath := flags.String("db", "data/morse.db", "encrypted archive path")
	phone := flags.String("phone", "", "phone number; prompted when empty")
	err := flags.Parse(args)
	if err != nil {
		return err
	}
	err = rejectExtraArgs(flags)
	if err != nil {
		return err
	}

	database, credentials, err := openLoginArchive(*databasePath, *accountID)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	existing, err := ensureAccountSlot(ctx, database, *accountID)
	if err != nil {
		return err
	}

	account, err := telegram.Login(ctx, telegram.Config{
		APIID:      credentials.APIID,
		APIHash:    credentials.APIHash,
		AccountID:  *accountID,
		Store:      database,
		Phone:      *phone,
		AppVersion: version,
	}, telegram.NewTerminalPrompter())
	if err != nil {
		if !existing {
			_ = database.DeleteSession(context.WithoutCancel(ctx), *accountID)
		}
		return err
	}

	err = database.UpsertAccount(ctx, store.Account{
		ID:          *accountID,
		UserID:      account.User.ID,
		DisplayName: displayName(account),
		Username:    account.User.Username,
	})
	if err != nil {
		if !existing {
			_ = database.DeleteSession(context.WithoutCancel(ctx), *accountID)
		}
		return err
	}
	fmt.Printf("Signed in as %s (id %d, account %q)\n", telegram.SanitizeLine(displayName(account)), account.User.ID, *accountID)
	return nil
}

func openLoginArchive(path, accountID string) (*store.Store, credentials, error) {
	idErr := store.ValidateAccountID(accountID)
	if idErr != nil {
		return nil, credentials{}, idErr
	}
	creds, err := readCredentials()
	if err != nil {
		return nil, credentials{}, err
	}
	database, err := openArchive(path, creds.Key)
	if err != nil {
		return nil, credentials{}, err
	}
	return database, creds, nil
}

func ensureAccountSlot(ctx context.Context, database *store.Store, accountID string) (bool, error) {
	accounts, err := database.ListAccounts(ctx)
	if err != nil {
		return false, err
	}
	for _, candidate := range accounts {
		if candidate.ID == accountID {
			return true, nil
		}
	}
	if len(accounts) >= 12 {
		return false, store.ErrAccountLimit
	}
	return false, nil
}

func displayName(account *telegram.Account) string {
	if account == nil || account.User == nil {
		return "Telegram user"
	}
	name := strings.TrimSpace(account.User.FirstName + " " + account.User.LastName)
	if name != "" {
		return name
	}
	if account.User.Username != "" {
		return "@" + account.User.Username
	}
	return "Telegram user"
}
