package ui

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

type messageActions interface {
	Edit(ctx context.Context, account, peer string, id int, text string) error
	Delete(ctx context.Context, account, peer string, id int, revoke bool) error
	Forward(ctx context.Context, account, peer string, id int, target string) error
	React(ctx context.Context, account, peer string, id int, emoji string) error
}

func (reg *accountRegistry) messageAction(w http.ResponseWriter, r *http.Request) {
	cfg := reg.snapshot()
	service, ok := cfg.Chats.(messageActions)
	if !ok {
		http.Error(w, "Message actions unavailable", http.StatusServiceUnavailable)
		return
	}
	account := activeAccount(r, cfg.Accounts)
	if account == "" || account != r.PostFormValue("account") {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	peer := strings.TrimSpace(r.PostFormValue("peer"))
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 32)
	if peer == "" || err != nil || id < 1 || !validAction(r.PostForm) {
		http.Error(w, "Invalid message action", http.StatusBadRequest)
		return
	}
	err = applyAction(r.Context(), service, account, peer, int(id), r.PostForm)
	if err != nil {
		http.Error(w, "Message action failed", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validAction(form url.Values) bool {
	switch form.Get("action") {
	case "edit":
		return validActionText(form.Get("text"), 4096)
	case "forward":
		return validActionText(form.Get("target"), 256)
	case "react":
		return validReaction(form)
	case "delete":
		return !form.Has("revoke") || form.Get("revoke") == "true" || form.Get("revoke") == "false"
	default:
		return false
	}
}

func validReaction(form url.Values) bool {
	// An explicit empty emoji removes the current reaction.
	emoji := form.Get("emoji")
	return form.Has("emoji") && (emoji == "" || validActionText(emoji, 32))
}

func validActionText(value string, limit int) bool {
	return strings.TrimSpace(value) != "" && utf8.ValidString(value) && utf8.RuneCountInString(value) <= limit
}

func applyAction(ctx context.Context, service messageActions, account, peer string, id int, form url.Values) error {
	switch form.Get("action") {
	case "edit":
		return service.Edit(ctx, account, peer, id, form.Get("text"))
	case "forward":
		return service.Forward(ctx, account, peer, id, strings.TrimSpace(form.Get("target")))
	case "delete":
		return service.Delete(ctx, account, peer, id, form.Get("revoke") == "true")
	default:
		return service.React(ctx, account, peer, id, form.Get("emoji"))
	}
}
