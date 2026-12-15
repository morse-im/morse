// Package telegram owns the MTProto client and encrypted session storage.
//
// It uses gotd directly instead of gotgproto: gotgproto beta22 pins an older
// gotd and persists sessions and peers in its own plaintext SQLite database.
// Our encrypted VFS and session store require injecting a session.Storage,
// which gotgproto does not expose.
package telegram

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/morse-im/morse/internal/store"
)

// Config describes one Telegram account.
type Config struct {
	Pool       *Pool
	APIID      int
	APIHash    string
	AccountID  string
	Store      *store.Store
	Phone      string
	AppVersion string
}

// Account is the result of a successful login.
type Account struct {
	User *tg.User
}

type authenticator struct {
	prompter Prompter
	phone    string
}

func (a authenticator) Phone(ctx context.Context) (string, error) {
	if a.phone != "" {
		return a.phone, nil
	}
	phone, err := a.prompter.Phone(ctx)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(phone), nil
}

func (a authenticator) Code(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
	return a.prompter.Code(ctx, sentCode)
}

func (a authenticator) Password(ctx context.Context) (string, error) {
	return a.prompter.Password(ctx)
}

func (authenticator) AcceptTermsOfService(context.Context, tg.HelpTermsOfService) error {
	return errors.New("telegram: sign-up is not supported")
}

func (authenticator) SignUp(context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, errors.New("telegram: sign-up is not supported")
}

// Login authenticates a user and stores the session in the encrypted archive.
// It returns after the session is saved; it does not keep the connection open.
func Login(ctx context.Context, cfg Config, prompter Prompter) (*Account, error) {
	if prompter == nil {
		return nil, errors.New("telegram: prompter is required")
	}

	var user *tg.User
	err := runClient(ctx, cfg, func(ctx context.Context, client *telegram.Client) error {
		flow := auth.NewFlow(authenticator{prompter: prompter, phone: cfg.Phone}, auth.SendCodeOptions{})
		authErr := client.Auth().IfNecessary(ctx, flow)
		if authErr != nil {
			return fmt.Errorf("telegram: authenticate: %w", authErr)
		}
		self, selfErr := client.Self(ctx)
		if selfErr != nil {
			return fmt.Errorf("telegram: read self: %w", selfErr)
		}
		user = self
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &Account{User: user}, nil
}

// Run executes fn with an authenticated client. The client and its API are
// valid only for the duration of fn; copying either out of the callback is
// invalid. The session must already exist in the encrypted store.
func Run(ctx context.Context, cfg Config, fn func(context.Context, *tg.Client, *tg.User) error) error {
	if fn == nil {
		return errors.New("telegram: callback is required")
	}
	if cfg.Pool != nil {
		c, err := cfg.Pool.acquire(ctx, cfg)
		if err != nil {
			return err
		}
		return c.run(ctx, fn)
	}
	if cfg.Store == nil {
		return errors.New("telegram: encrypted store is required")
	}
	_, sessionErr := cfg.Store.LoadSession(ctx, cfg.AccountID)
	if sessionErr != nil {
		if errors.Is(sessionErr, store.ErrNotFound) {
			return fmt.Errorf("telegram: no session for account %q; run morse login --account %q: %w", cfg.AccountID, cfg.AccountID, sessionErr)
		}
		return fmt.Errorf("telegram: load session for account %q: %w", cfg.AccountID, sessionErr)
	}
	return runClient(ctx, cfg, func(ctx context.Context, client *telegram.Client) error {
		self, err := client.Self(ctx)
		if err != nil {
			return fmt.Errorf("telegram: session is not authorized: %w", err)
		}
		return fn(ctx, client.API(), self)
	})
}

func runClient(ctx context.Context, cfg Config, fn func(context.Context, *telegram.Client) error) error {
	client, err := newClient(cfg, nil)
	if err != nil {
		return err
	}
	return client.Run(ctx, func(ctx context.Context) error {
		return fn(ctx, client)
	})
}

func newClient(cfg Config, updateHandler telegram.UpdateHandler) (*telegram.Client, error) {
	if cfg.APIID <= 0 {
		return nil, errors.New("telegram: API ID is required")
	}
	if cfg.APIHash == "" {
		return nil, errors.New("telegram: API hash is required")
	}
	if cfg.AccountID == "" {
		return nil, errors.New("telegram: account ID is required")
	}
	if cfg.Store == nil {
		return nil, errors.New("telegram: encrypted store is required")
	}

	return telegram.NewClient(cfg.APIID, cfg.APIHash, telegram.Options{
		SessionStorage: newEncryptedStorage(cfg.Store, cfg.AccountID),
		Device: telegram.DeviceConfig{
			DeviceModel:    "MORSE Desktop",
			SystemVersion:  runtime.GOOS,
			AppVersion:     cfg.AppVersion,
			SystemLangCode: "en",
			LangCode:       "en",
		},
		NoUpdates:     updateHandler == nil,
		UpdateHandler: updateHandler,
	}), nil
}
