package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
)

type fakeRemover struct {
	removed string
}

func (f *fakeRemover) RemoveAccount(_ context.Context, accountID string) error {
	f.removed = accountID
	return nil
}

const (
	confirmed    = "yes"
	removePath   = "/accounts/remove"
	confirmField = "confirm"
	otherID      = "other"
)

func accountPost(handler http.Handler, path string, form url.Values) *httptest.ResponseRecorder {
	form.Set(formCSRF, testToken)
	request := loopbackRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestRemoveAccount(t *testing.T) {
	remover := &fakeRemover{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID}, {ID: otherID}},
		Remover:  remover,
		Chats:    &fakeChatService{},
	})
	form := url.Values{chatAccountField: {testAccountID}, confirmField: {confirmed}}
	if got := accountPost(handler, removePath, form).Code; got != http.StatusSeeOther || remover.removed != testAccountID {
		t.Fatalf("status %d, removed %q", got, remover.removed)
	}
	if strings.Contains(withSession(t, handler, "/accounts").Body.String(), testAccountID) {
		t.Error("removed account still listed")
	}
	if !strings.Contains(withSession(t, handler, "/chats").Body.String(), `data-account="other"`) {
		t.Error("chats did not switch to remaining account")
	}
	if got := accountPost(handler, "/accounts/select", form).Code; got != http.StatusBadRequest {
		t.Errorf("select removed account = %d", got)
	}
	if got := accountPost(handler, removePath, form).Code; got != http.StatusConflict || remover.removed != testAccountID {
		t.Errorf("stale removal %d, removed %q", got, remover.removed)
	}
}

func TestRemoveAccountRequiresConfirmation(t *testing.T) {
	remover := &fakeRemover{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID}, {ID: otherID}},
		Remover:  remover,
	})
	for _, form := range []url.Values{{chatAccountField: {testAccountID}}, {confirmField: {confirmed}}, {chatAccountField: {otherID}, confirmField: {confirmed}}} {
		if got := accountPost(handler, removePath, form).Code; got < 400 || got >= 500 || remover.removed != "" {
			t.Errorf("status %d, removed %q", got, remover.removed)
		}
	}
}

func TestSwitchAccount(t *testing.T) {
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: testAccountID}, {ID: otherID}},
	})
	response := accountPost(handler, "/accounts/select", url.Values{chatAccountField: {otherID}})
	if got := response.Header().Get("Location"); got != "/chats" {
		t.Errorf("location = %q", got)
	}
	request := loopbackRequest(http.MethodGet, "/accounts", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	for _, cookie := range response.Result().Cookies() {
		request.AddCookie(cookie)
	}
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, request)
	if !strings.Contains(page.Body.String(), `<option value="other" selected`) {
		t.Error("active option is not selected")
	}
}

type blockingChats struct {
	fakeChatService

	started chan struct{}
}

func (b *blockingChats) Watch(ctx context.Context, _, _ string, _ func(context.Context, Message)) error {
	close(b.started)
	<-ctx.Done()
	return ctx.Err()
}

func TestRemovalStopsStream(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		chats := &blockingChats{started: make(chan struct{})}
		handler := NewWithConfig(Config{
			Token:    testToken,
			Accounts: []Account{{ID: testAccountID}},
			Remover:  &fakeRemover{},
			Chats:    chats,
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		request := loopbackRequest(http.MethodGet, "/chats/events?peer=@team&account=default", nil).WithContext(ctx)
		request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
		done := make(chan struct{})
		go func() {
			defer close(done)
			handler.ServeHTTP(httptest.NewRecorder(), request)
		}()
		select {
		case <-chats.started:
		case <-done:
			t.Fatal("stream did not start")
		}
		accountPost(handler, removePath, url.Values{chatAccountField: {testAccountID}, confirmField: {confirmed}})
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Error("stream still active after removal")
		}
		if !strings.Contains(withSession(t, handler, "/accounts").Body.String(), "No local accounts") {
			t.Error("last account still present")
		}
	})
}
