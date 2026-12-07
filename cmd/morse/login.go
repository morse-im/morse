package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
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

	apiID, err := strconv.Atoi(os.Getenv("MORSE_API_ID"))
	if err != nil || apiID <= 0 {
		return errors.New("MORSE_API_ID is missing or invalid; create an app at https://my.telegram.org/apps")
	}
	apiHash := strings.TrimSpace(os.Getenv("MORSE_API_HASH"))
	if apiHash == "" {
		return errors.New("MORSE_API_HASH is missing; create an app at https://my.telegram.org/apps")
	}
	key, err := hex.DecodeString(strings.TrimSpace(os.Getenv("MORSE_DB_KEY")))
	if err != nil || len(key) != 32 {
		return errors.New("MORSE_DB_KEY must be exactly 64 hexadecimal characters (32 bytes)")
	}

	database, err := store.Open(context.Background(), store.Config{Path: *databasePath, Key: key})
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	account, err := telegram.Login(ctx, telegram.Config{
		APIID:      apiID,
		APIHash:    apiHash,
		AccountID:  *accountID,
		Store:      database,
		Phone:      *phone,
		AppVersion: version,
	}, telegram.NewTerminalPrompter())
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
