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

type fakeSignOut struct {
	accounts []string
	err      error
}

func (f *fakeSignOut) SignOut(_ context.Context, accountID string) error {
	if f.err != nil {
		return f.err
	}
	f.accounts = append(f.accounts, accountID)
	return nil
}

func TestSignOutAccount(t *testing.T) {
	signOut := &fakeSignOut{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: "Default"}, {ID: otherID, DisplayName: "Other"}},
		SignOut:  signOut,
	})
	form := url.Values{chatAccountField: {testAccountID}, confirmField: {confirmed}}
	response := accountPost(handler, "/accounts/logout", form)
	if response.Code != http.StatusSeeOther || len(signOut.accounts) != 1 || signOut.accounts[0] != testAccountID {
		t.Fatalf("status = %d, calls = %v", response.Code, signOut.accounts)
	}
	accountsPage := withSession(t, handler, "/accounts").Body.String()
	if strings.Contains(accountsPage, `value="default"`) || !strings.Contains(accountsPage, "Other (other)") {
		t.Fatal("signed-out account is still listed")
	}
	if !strings.Contains(withSession(t, handler, "/chats").Body.String(), `data-account="other"`) {
		t.Fatal("chats did not switch to the remaining account")
	}
}

func TestSignOutAccountRequiresConfirmation(t *testing.T) {
	signOut := &fakeSignOut{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID}, {ID: otherID}},
		SignOut:  signOut,
	})
	for _, form := range []url.Values{
		{chatAccountField: {testAccountID}},
		{confirmField: {confirmed}},
		{chatAccountField: {otherID}, confirmField: {confirmed}},
	} {
		if got := accountPost(handler, "/accounts/logout", form).Code; got < 400 || got >= 500 || len(signOut.accounts) != 0 {
			t.Fatalf("status = %d, calls = %v", got, signOut.accounts)
		}
	}
	unavailable := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}})
	form := url.Values{chatAccountField: {testAccountID}, confirmField: {confirmed}}
	if got := accountPost(unavailable, "/accounts/logout", form).Code; got != http.StatusServiceUnavailable {
		t.Fatalf("unavailable status = %d", got)
	}
	failing := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}, SignOut: &fakeSignOut{err: errors.New("remote")}})
	if got := accountPost(failing, "/accounts/logout", form).Code; got != http.StatusBadGateway {
		t.Fatalf("failure status = %d", got)
	}
}

func TestAccountLabels(t *testing.T) {
	handler := NewWithConfig(Config{
		Token: testToken,
		Accounts: []Account{
			{ID: "a", DisplayName: aliceName},
			{ID: "b", DisplayName: bobName},
		},
	})
	request := loopbackRequest(http.MethodGet, "/chats", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	request.AddCookie(&http.Cookie{Name: accountCookie, Value: "b"})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if !strings.Contains(response.Body.String(), "Active account: <strong>Bob (b)</strong>") {
		t.Fatal("chats page missing the active account label")
	}
	page := withSession(t, handler, "/accounts").Body.String()
	if !strings.Contains(page, "Active account: <strong>Alice (a)</strong>") {
		t.Fatal("accounts page missing the active account label")
	}
}
