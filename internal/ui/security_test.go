package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const (
	testToken       = "secret"
	testAccountID   = "default"
	testNoStore     = "no-store"
	aliceName       = "Alice"
	bobName         = "Bob"
	invalidValue    = "bad"
	testMessageDate = "12:00"
)

func loopbackRequest(method, path string, body io.Reader) *http.Request {
	request := httptest.NewRequest(method, path, body)
	request.Host = "127.0.0.1"
	return request
}

func withSession(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	request := loopbackRequest(http.MethodGet, path, nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestSessionTokenRequired(t *testing.T) {
	handler := NewWithConfig(Config{Token: testToken})
	request := loopbackRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = loopbackRequest(http.MethodGet, "/?token="+testToken, nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("token status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if response.Header().Get("Location") != "/" {
		t.Fatalf("location = %q, want /", response.Header().Get("Location"))
	}
	cookies := response.Result().Cookies()
	if len(cookies) == 0 || cookies[0].Name != sessionCookie || cookies[0].Value != testToken {
		t.Fatalf("session cookie = %#v", cookies)
	}
}

func TestSessionCookieAllowsPage(t *testing.T) {
	handler := NewWithConfig(Config{Token: testToken})
	response := withSession(t, handler, "/")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body, _ := io.ReadAll(response.Body)
	if !strings.Contains(string(body), "Skip to main content") {
		t.Fatal("page did not render")
	}
}

func TestAccountSelectionRequiresCSRF(t *testing.T) {
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID, DisplayName: testDisplayName}},
	})
	form := url.Values{chatAccountField: {testAccountID}}
	request := loopbackRequest(http.MethodPost, "/accounts/select", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}

	form.Set("csrf", testToken)
	request = loopbackRequest(http.MethodPost, "/accounts/select", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if response.Header().Get("Location") != "/chats" {
		t.Fatalf("location = %q, want /chats", response.Header().Get("Location"))
	}
}

func TestAccountsPage(t *testing.T) {
	handler := NewWithConfig(Config{
		Token: testToken,
		Accounts: []Account{
			{ID: testAccountID, DisplayName: testDisplayName, Username: "default_user", LastUsed: "2026-12-08 10:00"},
		},
	})
	response := withSession(t, handler, "/accounts")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	body, _ := io.ReadAll(response.Body)
	for _, want := range []string{"<h1>Accounts</h1>", "default_user", "Use this account"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("accounts page does not contain %q", want)
		}
	}
}
