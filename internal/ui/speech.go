package ui

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// SpeechSettings are per-account automatic reading preferences.
type SpeechSettings struct {
	AutoRead   bool
	MutedPeers []string
}

// SpeechSettingsStore reads and saves per-account speech settings.
type SpeechSettingsStore interface {
	Speech(ctx context.Context, accountID string) (SpeechSettings, error)
	SaveSpeech(ctx context.Context, accountID string, settings SpeechSettings) error
}

func speechSettingsFor(ctx context.Context, cfg Config, accountID string) (SpeechSettings, bool) {
	if cfg.Speech == nil || accountID == "" {
		return SpeechSettings{}, false
	}
	settings, err := cfg.Speech.Speech(ctx, accountID)
	if err != nil {
		return SpeechSettings{}, false
	}
	return settings, true
}

func (reg *accountRegistry) saveSpeech(w http.ResponseWriter, r *http.Request) {
	reg.removeMu.Lock()
	defer reg.removeMu.Unlock()
	cfg := reg.snapshot()
	if cfg.Speech == nil {
		http.Error(w, "speech settings are unavailable", http.StatusServiceUnavailable)
		return
	}
	active := activeAccount(r, cfg.Accounts)
	if active == "" {
		http.Error(w, "no active account", http.StatusBadRequest)
		return
	}
	if r.PostFormValue("account") != active {
		http.Error(w, "Account changed. Reopen accounts.", http.StatusConflict)
		return
	}
	settings, err := cfg.Speech.Speech(r.Context(), active)
	if err != nil {
		http.Error(w, "could not load speech settings", http.StatusInternalServerError)
		return
	}
	settings.AutoRead = r.PostFormValue("auto-read") == formYes
	err = cfg.Speech.SaveSpeech(r.Context(), active, settings)
	if err != nil {
		http.Error(w, "could not save speech settings", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func chatAutoReadTarget(w http.ResponseWriter, r *http.Request, cfg Config) (string, string, bool) {
	if cfg.Speech == nil {
		http.Error(w, "speech settings are unavailable", http.StatusServiceUnavailable)
		return "", "", false
	}
	active := activeAccount(r, cfg.Accounts)
	peer := strings.TrimSpace(r.PostFormValue("peer"))
	if active == "" || peer == "" {
		http.Error(w, "account and peer are required", http.StatusBadRequest)
		return "", "", false
	}
	if r.PostFormValue("account") != active {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return "", "", false
	}
	return active, peer, true
}

func applyAutoReadAction(settings *SpeechSettings, action, peer string) bool {
	switch action {
	case actionPause:
		if !slices.Contains(settings.MutedPeers, peer) {
			settings.MutedPeers = append(settings.MutedPeers, peer)
		}
		return true
	case actionResume:
		settings.MutedPeers = slices.DeleteFunc(slices.Clone(settings.MutedPeers), func(item string) bool { return item == peer })
		return true
	default:
		return false
	}
}

func (reg *accountRegistry) setChatAutoRead(w http.ResponseWriter, r *http.Request) {
	cfg := reg.snapshot()
	active, peer, ok := chatAutoReadTarget(w, r, cfg)
	if !ok {
		return
	}
	settings, err := cfg.Speech.Speech(r.Context(), active)
	if err != nil {
		http.Error(w, "could not load speech settings", http.StatusInternalServerError)
		return
	}
	if !applyAutoReadAction(&settings, r.PostFormValue("action"), peer) {
		http.Error(w, "unknown auto-read action", http.StatusBadRequest)
		return
	}
	err = cfg.Speech.SaveSpeech(r.Context(), active, settings)
	if err != nil {
		http.Error(w, "could not save speech settings", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/chats?peer="+url.QueryEscape(peer)+"#message-text", http.StatusSeeOther)
}

func autoReadAllowed(cfg Config, message Message) bool {
	return cfg.Reader != nil && cfg.Speech != nil && !message.Out && !message.Deleted && strings.TrimSpace(message.Text) != ""
}

func autoReadText(ctx context.Context, cfg Config, account, peer string, message Message) (string, bool) {
	if !autoReadAllowed(cfg, message) {
		return "", false
	}
	settings, err := cfg.Speech.Speech(ctx, account)
	if err != nil || !settings.AutoRead || slices.Contains(settings.MutedPeers, peer) {
		return "", false
	}
	return strings.TrimSpace(message.Text), true
}

func autoReadMessage(ctx context.Context, cfg Config, account, peer string, message Message) {
	text, ok := autoReadText(ctx, cfg, account, peer, message)
	if !ok {
		return
	}
	go func() { _ = cfg.Reader.Read(text) }()
}
