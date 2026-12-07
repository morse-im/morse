package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/telegram"
)

func validateChatsLimit(limit int) error {
	if limit < 1 || limit > 100 {
		return errors.New("chats: limit must be between 1 and 100")
	}
	return nil
}

func handleChats(args []string) bool {
	if len(args) == 0 || args[0] != "chats" {
		return false
	}
	err := runChats(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
	return true
}

func runChats(args []string) error {
	flags := flag.NewFlagSet("morse chats", flag.ExitOnError)
	accountID := flags.String("account", "default", "account identifier used by the encrypted archive")
	databasePath := flags.String("db", "data/morse.db", "encrypted archive path")
	limit := flags.Int("limit", 50, "number of dialogs to request")
	err := flags.Parse(args)
	if err != nil {
		return err
	}
	err = rejectExtraArgs(flags)
	if err != nil {
		return err
	}
	limitErr := validateChatsLimit(*limit)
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

	runErr := telegram.Run(ctx, telegram.Config{
		APIID:      credentials.APIID,
		APIHash:    credentials.APIHash,
		AccountID:  *accountID,
		Store:      database,
		AppVersion: version,
	}, func(ctx context.Context, api *tg.Client, self *tg.User) error {
		result, dialogsErr := api.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
			OffsetPeer: &tg.InputPeerEmpty{},
			Limit:      *limit,
		})
		if dialogsErr != nil {
			return fmt.Errorf("chats: request dialogs: %w", dialogsErr)
		}
		printDialogs(self, result)
		return nil
	})
	if runErr != nil {
		return runErr
	}
	touchAccount(ctx, database, *accountID)
	return nil
}

func printDialogs(self *tg.User, result tg.MessagesDialogsClass) {
	if self != nil {
		fmt.Printf("Signed in as %s (id %d)\n", telegram.SanitizeLine(displayName(&telegram.Account{User: self})), self.ID)
	}
	dialogs, users, chats := dialogParts(result)
	names := make(map[peerKey]string, len(users)+len(chats))
	for _, user := range users {
		if value, ok := user.(*tg.User); ok {
			names[peerKey{kind: "user", id: value.ID}] = userTitle(value)
		}
	}
	for _, chat := range chats {
		switch value := chat.(type) {
		case *tg.Chat:
			names[peerKey{kind: "chat", id: value.ID}] = value.Title
		case *tg.Channel:
			names[peerKey{kind: "channel", id: value.ID}] = value.Title
		}
	}
	for _, dialog := range dialogs {
		value, ok := dialog.(*tg.Dialog)
		if !ok {
			continue
		}
		title := telegram.SanitizeLine(peerTitle(value.Peer, names))
		if title == "" {
			title = "Unnamed chat"
		}
		fmt.Printf("%s, %d unread\n", title, value.UnreadCount)
	}
}

func dialogParts(result tg.MessagesDialogsClass) ([]tg.DialogClass, []tg.UserClass, []tg.ChatClass) {
	switch value := result.(type) {
	case *tg.MessagesDialogs:
		return value.Dialogs, value.Users, value.Chats
	case *tg.MessagesDialogsSlice:
		return value.Dialogs, value.Users, value.Chats
	default:
		return nil, nil, nil
	}
}

type peerKey struct {
	kind string
	id   int64
}

func peerTitle(peer tg.PeerClass, names map[peerKey]string) string {
	switch value := peer.(type) {
	case *tg.PeerUser:
		return names[peerKey{kind: "user", id: value.UserID}]
	case *tg.PeerChat:
		return names[peerKey{kind: "chat", id: value.ChatID}]
	case *tg.PeerChannel:
		return names[peerKey{kind: "channel", id: value.ChannelID}]
	default:
		return ""
	}
}

func userTitle(user *tg.User) string {
	name := user.FirstName
	if user.LastName != "" {
		if name != "" {
			name += " "
		}
		name += user.LastName
	}
	if name != "" {
		return name
	}
	if user.Username != "" {
		return "@" + user.Username
	}
	return fmt.Sprintf("User %d", user.ID)
}
