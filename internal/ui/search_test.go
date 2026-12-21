package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type searchableChats struct{ ChatService }

func (searchableChats) Search(_ context.Context, account, peer, q string, limit, before int) ([]Message, error) {
	if account != "a" || peer != testPeer || q != "needle" {
		return nil, context.Canceled
	}
	var rows []Message
	if before == 0 {
		before = 23
	}
	for id := before - 1; id > 0 && len(rows) < limit; id-- {
		rows = append(rows, Message{ID: id, Text: "needle <b>"})
	}
	return rows, nil
}

func requestSearch(t *testing.T, account, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/chats/search?peer=%40team&account="+account, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	searchMessages(w, r, Config{Accounts: []Account{{ID: "a"}}, Chats: searchableChats{}})
	return w
}

func TestSearchContinuation(t *testing.T) {
	for _, tc := range []struct {
		body                     string
		count, first, last, next int
	}{{"q=+needle+", 20, 22, 3, 3}, {"q=needle&before=3", 2, 2, 1, 0}, {"q=needle&before=1", 0, 0, 0, 0}} {
		w := requestSearch(t, "a", tc.body)
		var page struct {
			Results []struct {
				ID   int    `json:"ID"`
				Text string `json:"Text"`
			} `json:"results"`
			Before int `json:"before"`
		}
		err := json.Unmarshal(w.Body.Bytes(), &page)
		if err != nil || page.Results == nil || len(page.Results) != tc.count || page.Before != tc.next {
			t.Fatalf("%s: %s", tc.body, w.Body)
		}
		if tc.count > 0 && (page.Results[0].ID != tc.first || page.Results[tc.count-1].ID != tc.last || page.Results[0].Text != "needle <b>") {
			t.Fatalf("wrong results: %+v", page)
		}
	}
}

func TestSearchValidation(t *testing.T) {
	for _, body := range []string{"q=+", "q=needle&before=0", "q=needle&before=-1", "q=needle&before=2147483648", "q=needle&before=x"} {
		if w := requestSearch(t, "a", body); w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d", body, w.Code)
		}
	}
	if w := requestSearch(t, "b", "q=needle"); w.Code != http.StatusConflict {
		t.Fatalf("stale account: %d", w.Code)
	}
	if w := requestSearch(t, "a", "q=secret"); w.Code != http.StatusBadGateway || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("error: %d %s", w.Code, w.Body)
	}
}
