package ui

import (
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

const (
	testActionEdit    = "edit"
	testActionDelete  = "delete"
	testActionForward = "forward"
	testActionReact   = "react"
	testRevokeField   = "revoke"
	testEmojiField    = "emoji"
	testActionField   = "action"
)

type actionCall struct {
	account, peer string
	id            int
	action, value string
}

type actionService struct {
	fakeChatService

	call actionCall
	err  error
}

func (s *actionService) Edit(_ context.Context, account, peer string, id int, text string) error {
	s.call = actionCall{account, peer, id, testActionEdit, text}
	return s.err
}

func (s *actionService) Delete(_ context.Context, account, peer string, id int, revoke bool) error {
	s.call = actionCall{account, peer, id, testActionDelete, strconv.FormatBool(revoke)}
	return s.err
}

func (s *actionService) Forward(_ context.Context, account, peer string, id int, target string) error {
	s.call = actionCall{account, peer, id, testActionForward, target}
	return s.err
}

func (s *actionService) React(_ context.Context, account, peer string, id int, emoji string) error {
	s.call = actionCall{account, peer, id, testActionReact, emoji}
	return s.err
}

func postAction(t *testing.T, service ChatService, fields url.Values, status int) {
	t.Helper()
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}, Chats: service})
	form := url.Values{"csrf": {testToken}, chatAccountField: {testAccountID}, chatPeerField: {testPeer}, "id": {"7"}}
	maps.Copy(form, fields)
	request := loopbackRequest(http.MethodPost, "/chats/action", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != status || strings.Contains(response.Body.String(), context.Canceled.Error()) {
		t.Errorf("got %d %q, want %d without service details", response.Code, response.Body.String(), status)
	}
}

func TestMessageAction(t *testing.T) {
	for _, tc := range []struct{ action, key, value, want string }{
		{testActionEdit, chatTextField, " new text ", " new text "},
		{testActionDelete, testRevokeField, "true", "true"},
		{testActionDelete, testRevokeField, "false", "false"},
		{testActionForward, "target", " @other ", "@other"},
		{testActionReact, testEmojiField, "👍", "👍"},
		{testActionReact, testEmojiField, "", ""},
	} {
		service := &actionService{}
		postAction(t, service, url.Values{testActionField: {tc.action}, tc.key: {tc.value}}, http.StatusNoContent)
		if want := (actionCall{testAccountID, testPeer, 7, tc.action, tc.want}); service.call != want {
			t.Errorf("got %+v, want %+v", service.call, want)
		}
	}
}

func TestMessageActionRejected(t *testing.T) {
	service := &actionService{}
	for _, fields := range []url.Values{
		{testActionField: {"unknown"}},
		{testActionField: {testActionReact}},
		{testActionField: {testActionEdit}, chatTextField: {" "}},
		{testActionField: {testActionEdit}, chatTextField: {strings.Repeat("x", 4097)}},
		{testActionField: {testActionForward}, "target": {" "}},
		{testActionField: {testActionReact}, testEmojiField: {" "}},
		{testActionField: {testActionDelete}, testRevokeField: {"maybe"}},
		{testActionField: {testActionDelete}, "id": {"0"}},
		{testActionField: {testActionDelete}, "id": {"2147483648"}},
		{testActionField: {testActionDelete}, chatPeerField: {" "}},
	} {
		postAction(t, service, fields, http.StatusBadRequest)
	}
	postAction(t, service, url.Values{testActionField: {testActionDelete}, "csrf": {invalidValue}}, http.StatusForbidden)
	postAction(t, service, url.Values{testActionField: {testActionDelete}, chatAccountField: {"other"}}, http.StatusConflict)
	if service.call != (actionCall{}) {
		t.Fatal("invalid request reached service")
	}
	postAction(t, &fakeChatService{}, url.Values{testActionField: {testActionDelete}}, http.StatusServiceUnavailable)
	service.err = context.Canceled
	postAction(t, service, url.Values{testActionField: {testActionDelete}}, http.StatusBadGateway)
}
