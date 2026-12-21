package ui

import (
	"context"
	"errors"
	"net/http"
)

// ErrGhostMode is returned when Ghost Mode blocks a server-side side effect.
var ErrGhostMode = errors.New("ui: Ghost Mode hides read receipts")

const formYes = "yes"

// PrivacySettings are per-account Ghost Mode preferences.
type PrivacySettings struct {
	GhostMode bool
}

// PrivacySettingsStore reads and saves per-account privacy settings.
type PrivacySettingsStore interface {
	Privacy(ctx context.Context, accountID string) (PrivacySettings, error)
	SavePrivacy(ctx context.Context, accountID string, settings PrivacySettings) error
}

func (reg *accountRegistry) savePrivacy(w http.ResponseWriter, r *http.Request) {
	reg.removeMu.Lock()
	defer reg.removeMu.Unlock()
	cfg := reg.snapshot()
	if cfg.Privacy == nil {
		http.Error(w, "privacy settings are unavailable", http.StatusServiceUnavailable)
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
	settings := PrivacySettings{GhostMode: r.PostFormValue("ghost-mode") == formYes}
	err := cfg.Privacy.SavePrivacy(r.Context(), active, settings)
	if err != nil {
		http.Error(w, "could not save privacy settings", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}
