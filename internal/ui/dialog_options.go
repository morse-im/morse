package ui

import (
	"context"
	"net/http"
)

type dialogOptionService interface {
	DialogOption(ctx context.Context, account, peer, action string) (bool, bool, error)
}

func dialogOptions(w http.ResponseWriter, r *http.Request, cfg Config) {
	account, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	service, ok := cfg.Chats.(dialogOptionService)
	if !ok {
		http.Error(w, "Chat options unavailable", http.StatusServiceUnavailable)
		return
	}
	action := r.PostFormValue("action")
	switch action {
	case "status", "pin", "unpin", "mute", "unmute":
	default:
		http.Error(w, "Invalid chat option", http.StatusBadRequest)
		return
	}
	pinned, muted, err := service.DialogOption(r.Context(), account, peer, action)
	if err != nil {
		http.Error(w, "Could not access chat options.", http.StatusBadGateway)
		return
	}
	if action != "status" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, struct {
		Pinned bool `json:"pinned"`
		Muted  bool `json:"muted"`
	}{pinned, muted})
}
