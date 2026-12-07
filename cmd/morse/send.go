package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/morse-im/morse/internal/telegram"
)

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
	message := *text
	if *textFile != "" {
		data, readErr := os.ReadFile(*textFile)
		if readErr != nil {
			return fmt.Errorf("read -text-file: %w", readErr)
		}
		message = string(data)
	}
	if strings.TrimSpace(message) == "" {
		return errors.New("-text or -text-file is required")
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
	return telegram.SendText(context.Background(), telegram.Config{
		APIID:      credentials.APIID,
		APIHash:    credentials.APIHash,
		AccountID:  *accountID,
		Store:      database,
		AppVersion: version,
	}, *peer, message)
}
