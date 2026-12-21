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
	settings.AutoRead = r.PostFormValue("auto-read") == "yes"
	err = cfg.Speech.SaveSpeech(r.Context(), active, settings)
	if err != nil {
		http.Error(w, "could not save speech settings", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func (reg *accountRegistry) setChatAutoRead(w http.ResponseWriter, r *http.Request) {
	cfg := reg.snapshot()
	if cfg.Speech == nil {
		http.Error(w, "speech settings are unavailable", http.StatusServiceUnavailable)
		return
	}
	active := activeAccount(r, cfg.Accounts)
	peer := strings.TrimSpace(r.PostFormValue("peer"))
	if active == "" || peer == "" {
		http.Error(w, "account and peer are required", http.StatusBadRequest)
		return
	}
	if r.PostFormValue("account") != active {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	settings, err := cfg.Speech.Speech(r.Context(), active)
	if err != nil {
		http.Error(w, "could not load speech settings", http.StatusInternalServerError)
		return
	}
	switch r.PostFormValue("action") {
	case "pause":
		if !slices.Contains(settings.MutedPeers, peer) {
			settings.MutedPeers = append(settings.MutedPeers, peer)
		}
	case "resume":
		settings.MutedPeers = slices.DeleteFunc(slices.Clone(settings.MutedPeers), func(item string) bool { return item == peer })
	default:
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

func autoReadMessage(ctx context.Context, cfg Config, account, peer string, message Message) {
	if cfg.Reader == nil || cfg.Speech == nil || message.Out || message.Deleted {
		return
	}
	text := strings.TrimSpace(message.Text)
	if text == "" {
		return
	}
	settings, ok := speechSettingsFor(ctx, cfg, account)
	if !ok || !settings.AutoRead || slices.Contains(settings.MutedPeers, peer) {
		return
	}
	go func() { _ = cfg.Reader.Read(text) }()
}
