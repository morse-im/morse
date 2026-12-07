package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/morse-im/morse/internal/telegram"
)

func readMessage(text, textFile string) (string, error) {
	if text != "" && textFile != "" {
		return "", errors.New("use either -text or -text-file, not both")
	}
	message := text
	if textFile != "" {
		info, statErr := os.Stat(textFile)
		if statErr != nil {
			return "", fmt.Errorf("read -text-file: %w", statErr)
		}
		if info.Size() > 64*1024 {
			return "", errors.New("-text-file is too large")
		}
		data, readErr := os.ReadFile(textFile) // #nosec G304 -- path is the user's explicit -text-file.
		if readErr != nil {
			return "", fmt.Errorf("read -text-file: %w", readErr)
		}
		message = string(data)
	}
	if strings.TrimSpace(message) == "" {
		return "", errors.New("-text or -text-file is required")
	}
	if utf8.RuneCountInString(message) > 4096 {
		return "", errors.New("message is longer than Telegram's 4096-character limit")
	}
	return message, nil
}

func handleSend(args []string) bool {
	if len(args) == 0 || args[0] != "send" {
		return false
	}
	err := runSend(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
	return true
}

func runSend(args []string) error {
	flags := flag.NewFlagSet("morse send", flag.ExitOnError)
	accountID := flags.String("account", "default", "account identifier")
	databasePath := flags.String("db", "data/morse.db", "encrypted archive path")
	peer := flags.String("peer", "", "peer: @username or me")
	text := flags.String("text", "", "message text (visible in process arguments)")
	textFile := flags.String("text-file", "", "read the message from a protected file")
	err := flags.Parse(args)
	if err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return errors.New("unexpected positional arguments; use -peer and -text-file")
	}
	if *peer == "" {
		return errors.New("-peer is required")
	}
	message, messageErr := readMessage(*text, *textFile)
	if messageErr != nil {
		return messageErr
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
	err = telegram.SendText(ctx, telegram.Config{
		APIID:      credentials.APIID,
		APIHash:    credentials.APIHash,
		AccountID:  *accountID,
		Store:      database,
		AppVersion: version,
	}, *peer, message)
	if err != nil {
		return err
	}
	touchErr := touchAccount(ctx, database, *accountID)
	if touchErr != nil {
		return touchErr
	}
	fmt.Printf("Sent to %s (%d characters)\n", telegram.SanitizeLine(*peer), utf8.RuneCountInString(message))
	return nil
}
