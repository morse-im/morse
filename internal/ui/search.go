package ui

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type messageSearcher interface {
	Search(ctx context.Context, account, peer, query string, limit, beforeID int) ([]Message, error)
}

const searchBatch = 20

type searchResponse struct {
	Results []Message `json:"results"`
	Before  int       `json:"before"`
}

func searchMessages(w http.ResponseWriter, r *http.Request, cfg Config) {
	account, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	service, ok := cfg.Chats.(messageSearcher)
	if !ok {
		http.Error(w, "Search unavailable", http.StatusServiceUnavailable)
		return
	}
	query, before, ok := searchParams(r)
	if !ok {
		http.Error(w, "Invalid search text or cursor", http.StatusBadRequest)
		return
	}
	rows, err := service.Search(r.Context(), account, peer, query, searchBatch+1, before)
	if err != nil {
		http.Error(w, "Could not search this chat.", http.StatusBadGateway)
		return
	}
	writeSearchPage(w, rows)
}

func searchParams(r *http.Request) (string, int, bool) {
	query := strings.TrimSpace(r.PostFormValue("q"))
	if query == "" || !utf8.ValidString(query) || utf8.RuneCountInString(query) > 256 {
		return "", 0, false
	}
	if !r.PostForm.Has("before") {
		return query, 0, true
	}
	id, err := strconv.ParseInt(r.PostForm.Get("before"), 10, 32)
	return query, int(id), err == nil && id > 0
}

func writeSearchPage(w http.ResponseWriter, rows []Message) {
	page := searchResponse{Results: rows}
	if len(rows) > searchBatch {
		page.Results = rows[:searchBatch]
		page.Before = rows[searchBatch-1].ID
	} else if rows == nil {
		page.Results = []Message{}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, page)
}
