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

	credentials, err := readCredentials()
	if err != nil {
		return err
	}
	database, err := openArchive(*databasePath, credentials.Key)
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	account, err := telegram.Login(ctx, telegram.Config{
		APIID:      credentials.APIID,
		APIHash:    credentials.APIHash,
		AccountID:  *accountID,
		Store:      database,
		Phone:      *phone,
		AppVersion: version,
	}, telegram.NewTerminalPrompter())
	if err != nil {
		return err
	}

	err = database.UpsertAccount(ctx, store.Account{
		ID:          *accountID,
		UserID:      account.User.ID,
		DisplayName: displayName(account),
		Username:    account.User.Username,
	})
	if err != nil {
		return err
	}
	fmt.Printf("Signed in as %s (id %d, account %q)\n", displayName(account), account.User.ID, *accountID)
	return nil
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
