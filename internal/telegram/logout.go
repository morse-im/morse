package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

// LogOut revokes the current session on Telegram's servers.
func LogOut(ctx context.Context, cfg Config) error {
	return Run(ctx, cfg, func(ctx context.Context, api *tg.Client, _ *tg.User) error {
		_, err := api.AuthLogOut(ctx)
		if err != nil {
			return fmt.Errorf("telegram: log out: %w", err)
		}
		return nil
	})
}
