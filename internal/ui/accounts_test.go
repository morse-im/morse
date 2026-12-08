package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type fakeRemover struct {
	removed string
}

func (f *fakeRemover) RemoveAccount(_ context.Context, accountID string) error {
	f.removed = accountID
	return nil
}

func TestRemoveAccount(t *testing.T) {
	remover := &fakeRemover{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Remover:  remover,
	})
	form := url.Values{formCSRF: {testToken}, "confirm": {"yes"}}
	request := loopbackRequest(http.MethodPost, "/accounts/remove", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if remover.removed != testAccountID {
		t.Fatalf("removed = %q, want %q", remover.removed, testAccountID)
	}
}

func TestRemoveAccountRequiresConfirmation(t *testing.T) {
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
		Remover:  &fakeRemover{},
	})
	form := url.Values{formCSRF: {testToken}}
	request := loopbackRequest(http.MethodPost, "/accounts/remove", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
