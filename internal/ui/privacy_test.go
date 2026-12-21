package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type fakePrivacy struct {
	values map[string]PrivacySettings
	err    error
}

func (f *fakePrivacy) Privacy(_ context.Context, accountID string) (PrivacySettings, error) {
	if f.err != nil {
		return PrivacySettings{}, f.err
	}
	return f.values[accountID], nil
}

func (f *fakePrivacy) SavePrivacy(_ context.Context, accountID string, settings PrivacySettings) error {
	if f.err != nil {
		return f.err
	}
	if f.values == nil {
		f.values = make(map[string]PrivacySettings)
	}
	f.values[accountID] = settings
	return nil
}

func TestPrivacySettingsSave(t *testing.T) {
	privacy := &fakePrivacy{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: "a", DisplayName: "Alice"}, {ID: "b", DisplayName: "Bob"}},
		Privacy:  privacy,
	})
	page := withSession(t, handler, "/accounts").Body.String()
	if !strings.Contains(page, `action="/accounts/privacy"`) || !strings.Contains(page, `name="ghost-mode"`) {
		t.Fatal("accounts page missing privacy form")
	}
	response := accountPost(handler, "/accounts/privacy", url.Values{chatAccountField: {"a"}, "ghost-mode": {"yes"}})
	if response.Code != http.StatusSeeOther || !privacy.values["a"].GhostMode {
		t.Fatalf("save status = %d, values = %+v", response.Code, privacy.values)
	}
	if privacy.values["b"].GhostMode {
		t.Fatal("privacy setting leaked to another account")
	}
	page = withSession(t, handler, "/accounts").Body.String()
	if !strings.Contains(page, "checked") {
		t.Fatal("saved Ghost Mode is not reflected in the form")
	}
	form := url.Values{chatAccountField: {"b"}, "ghost-mode": {"yes"}}
	if rec := accountRequest(handler, http.MethodPost, "/accounts/privacy", "b", form); rec.Code != http.StatusSeeOther || !privacy.values["b"].GhostMode {
		t.Fatalf("second account save status = %d, values = %+v", rec.Code, privacy.values)
	}
	clearForm := url.Values{chatAccountField: {"b"}}
	if rec := accountRequest(handler, http.MethodPost, "/accounts/privacy", "b", clearForm); rec.Code != http.StatusSeeOther || privacy.values["b"].GhostMode {
		t.Fatalf("clear status = %d, values = %+v", rec.Code, privacy.values)
	}
}

func TestPrivacySettingsValidation(t *testing.T) {
	unavailable := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}})
	if got := accountPost(unavailable, "/accounts/privacy", url.Values{chatAccountField: {testAccountID}}).Code; got != http.StatusServiceUnavailable {
		t.Fatalf("unavailable status = %d", got)
	}
	failing := NewWithConfig(Config{
		Token: testToken, Accounts: []Account{{ID: testAccountID}}, Privacy: &fakePrivacy{err: errors.New("boom")},
	})
	if got := withSession(t, failing, "/accounts").Code; got != http.StatusInternalServerError {
		t.Fatalf("load failure status = %d", got)
	}
	if got := accountPost(failing, "/accounts/privacy", url.Values{chatAccountField: {testAccountID}}).Code; got != http.StatusInternalServerError {
		t.Fatalf("save failure status = %d", got)
	}
	stale := NewWithConfig(Config{
		Token: testToken, Accounts: []Account{{ID: testAccountID}, {ID: otherID}}, Privacy: &fakePrivacy{},
	})
	if got := accountPost(stale, "/accounts/privacy", url.Values{chatAccountField: {otherID}}).Code; got != http.StatusConflict {
		t.Fatalf("stale account status = %d", got)
	}
}

func TestMarkReadGhostMode(t *testing.T) {
	chats := &readChats{err: ErrGhostMode}
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/chats/mark-read?account=a&peer=%40team", nil)
	record := httptest.NewRecorder()
	markRead(record, request, Config{Accounts: []Account{{ID: "a"}}, Chats: chats})
	if record.Code != http.StatusConflict || !strings.Contains(record.Body.String(), "Ghost Mode") {
		t.Fatalf("ghost mark-read = %d %s", record.Code, record.Body.String())
	}
}
