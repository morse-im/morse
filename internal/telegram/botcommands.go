package telegram

import (
	"context"
	"regexp"

	"github.com/gotd/td/tg"
)

// BotCommand contains a Telegram command name without the leading slash.
type BotCommand struct {
	Command     string
	Description string
}

// BotCommands returns the commands advertised in a private bot conversation.
func BotCommands(ctx context.Context, cfg Config, peer string) ([]BotCommand, error) {
	var rows []BotCommand
	err := Run(ctx, cfg, func(ctx context.Context, client *tg.Client, _ *tg.User) error {
		input, err := resolvePeer(ctx, client, peer, cfg)
		if err != nil {
			return err
		}
		rows, err = userBotCommands(ctx, input, client.UsersGetFullUser)
		return err
	})
	return rows, err
}

var botCommandName = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

type fullUserLookup func(context.Context, tg.InputUserClass) (*tg.UsersUserFull, error)

func userBotCommands(ctx context.Context, peer tg.InputPeerClass, get fullUserLookup) ([]BotCommand, error) {
	user, ok := peer.(*tg.InputPeerUser)
	if !ok {
		return nil, nil
	}
	result, err := get(ctx, &tg.InputUser{UserID: user.UserID, AccessHash: user.AccessHash})
	if err != nil {
		return nil, err
	}
	commands := result.FullUser.BotInfo.Commands
	rows := make([]BotCommand, 0, len(commands))
	for _, cmd := range commands {
		if botCommandName.MatchString(cmd.Command) {
			rows = append(rows, BotCommand{Command: cmd.Command, Description: cmd.Description})
		}
	}
	return rows, nil
}
