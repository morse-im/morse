package ui

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Draft represents the text and optional reply target of one local composer.
type Draft struct {
	Text    string `json:"text"`
	ReplyTo int    `json:"replyTo"`
}

type draftService interface {
	LoadDraft(ctx context.Context, account, peer string) (Draft, error)
	SaveDraft(ctx context.Context, account, peer string, d Draft) error
}

func (reg *accountRegistry) draft(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cfg := reg.snapshot()
	service, ok := cfg.Chats.(draftService)
	if !ok {
		http.Error(w, "Drafts unavailable", http.StatusServiceUnavailable)
		return
	}
	values, err := draftValues(r)
	if err != nil {
		http.Error(w, "Invalid draft form", http.StatusBadRequest)
		return
	}
	account := activeAccount(r, cfg.Accounts)
	if account == "" || values.Get("account") != account {
		http.Error(w, "Draft account changed", http.StatusConflict)
		return
	}
	peer := strings.TrimSpace(values.Get("peer"))
	if !validChatPeer(peer) {
		http.Error(w, "Invalid draft peer", http.StatusBadRequest)
		return
	}
	if r.Method == http.MethodPost {
		saveDraft(w, r, service, account, peer)
		return
	}
	d, err := service.LoadDraft(r.Context(), account, peer)
	if err != nil {
		http.Error(w, "Could not load draft", http.StatusInternalServerError)
		return
	}
	writeJSON(w, d)
}

func draftValues(r *http.Request) (url.Values, error) {
	if r.Method != http.MethodPost {
		return r.URL.Query(), nil
	}
	err := r.ParseForm()
	return r.PostForm, err
}

func validChatPeer(peer string) bool {
	return peer != "" && len(peer) <= 256 && utf8.ValidString(peer)
}

func parseDraft(form url.Values) (Draft, bool) {
	text := form.Get("text")
	if !form.Has("text") || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 4096 {
		return Draft{}, false
	}
	raw := form.Get("reply-to")
	if raw == "" {
		return Draft{Text: text}, true
	}
	id, err := strconv.ParseInt(raw, 10, 32)
	return Draft{Text: text, ReplyTo: int(id)}, err == nil && id > 0
}

func saveDraft(w http.ResponseWriter, r *http.Request, service draftService, account, peer string) {
	d, ok := parseDraft(r.PostForm)
	if !ok {
		http.Error(w, "Invalid draft", http.StatusBadRequest)
		return
	}
	err := service.SaveDraft(r.Context(), account, peer, d)
	if err != nil {
		http.Error(w, "Could not save draft", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
