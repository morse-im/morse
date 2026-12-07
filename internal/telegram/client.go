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

// Config describes one interactive Telegram login.
type Config struct {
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
	API  *tg.Client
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
	if prompter == nil {
		return nil, errors.New("telegram: prompter is required")
	}

	storage := newEncryptedStorage(cfg.Store, cfg.AccountID)
	client := telegram.NewClient(cfg.APIID, cfg.APIHash, telegram.Options{
		SessionStorage: storage,
		Device: telegram.DeviceConfig{
			DeviceModel:    "MORSE Desktop",
			SystemVersion:  runtime.GOOS,
			AppVersion:     cfg.AppVersion,
			SystemLangCode: "en",
			LangCode:       "en",
		},
		NoUpdates: true,
	})

	var user *tg.User
	err := client.Run(ctx, func(ctx context.Context) error {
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
	return &Account{User: user, API: client.API()}, nil
}
