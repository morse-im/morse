package ui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	speechPath   = "/accounts/speech"
	autoReadKey  = "auto-read"
	autoReadPath = "/chats/auto-read"
	actionField  = "action"
)

type fakeSpeech struct {
	mu               sync.Mutex
	values           map[string]SpeechSettings
	readErr, saveErr error
}

func (f *fakeSpeech) Speech(_ context.Context, accountID string) (SpeechSettings, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.readErr != nil {
		return SpeechSettings{}, f.readErr
	}
	settings := f.values[accountID]
	return SpeechSettings{AutoRead: settings.AutoRead, MutedPeers: slices.Clone(settings.MutedPeers)}, nil
}

func (f *fakeSpeech) SaveSpeech(_ context.Context, accountID string, settings SpeechSettings) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveErr != nil {
		return f.saveErr
	}
	if f.values == nil {
		f.values = make(map[string]SpeechSettings)
	}
	f.values[accountID] = SpeechSettings{AutoRead: settings.AutoRead, MutedPeers: slices.Clone(settings.MutedPeers)}
	return nil
}

func (f *fakeSpeech) get(accountID string) SpeechSettings {
	f.mu.Lock()
	defer f.mu.Unlock()
	settings := f.values[accountID]
	return SpeechSettings{AutoRead: settings.AutoRead, MutedPeers: slices.Clone(settings.MutedPeers)}
}

func TestSpeechSettingsForm(t *testing.T) {
	speech := &fakeSpeech{values: map[string]SpeechSettings{"a": {MutedPeers: []string{testPeer}}}}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: "a", DisplayName: aliceName}, {ID: "b", DisplayName: bobName}},
		Speech:   speech,
	})
	page := withSession(t, handler, accountsPath).Body.String()
	if !strings.Contains(page, `action="/accounts/speech"`) || !strings.Contains(page, `name="auto-read"`) {
		t.Fatal("accounts page missing speech form")
	}
	response := accountPost(handler, speechPath, url.Values{chatAccountField: {"a"}, autoReadKey: {confirmed}})
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save status = %d", response.Code)
	}
	saved := speech.get("a")
	if !saved.AutoRead || !slices.Equal(saved.MutedPeers, []string{testPeer}) {
		t.Fatalf("saved = %+v", saved)
	}
	if speech.get("b").AutoRead {
		t.Fatal("speech setting leaked to another account")
	}
	if !strings.Contains(withSession(t, handler, accountsPath).Body.String(), "checked") {
		t.Fatal("saved AutoRead is not reflected in the form")
	}
	form := url.Values{chatAccountField: {testAccountID}}
	if rec := accountRequest(handler, http.MethodPost, speechPath, "b", url.Values{chatAccountField: {"b"}, autoReadKey: {confirmed}}); rec.Code != http.StatusSeeOther || !speech.get("b").AutoRead {
		t.Fatalf("second account save = %d, %+v", rec.Code, speech.get("b"))
	}
	form = url.Values{chatAccountField: {"b"}}
	if rec := accountRequest(handler, http.MethodPost, speechPath, "b", form); rec.Code != http.StatusSeeOther || speech.get("b").AutoRead {
		t.Fatalf("clear = %d, %+v", rec.Code, speech.get("b"))
	}
}

func TestSpeechSettingsValidation(t *testing.T) {
	unavailable := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}})
	if got := accountPost(unavailable, speechPath, url.Values{chatAccountField: {"a"}}).Code; got != http.StatusServiceUnavailable {
		t.Fatalf("unavailable status = %d", got)
	}
	if strings.Contains(withSession(t, unavailable, accountsPath).Body.String(), speechPath) {
		t.Fatal("speech form shown without a speech store")
	}
	brokenRead := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Speech: &fakeSpeech{readErr: errors.New("read")}})
	if got := withSession(t, brokenRead, accountsPath).Code; got != http.StatusInternalServerError {
		t.Fatalf("read failure status = %d", got)
	}
	brokenSave := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Speech: &fakeSpeech{saveErr: errors.New("save")}})
	if got := accountPost(brokenSave, speechPath, url.Values{chatAccountField: {"a"}}).Code; got != http.StatusInternalServerError {
		t.Fatalf("save failure status = %d", got)
	}
	stale := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}, {ID: otherID}}, Speech: &fakeSpeech{}})
	if got := accountPost(stale, speechPath, url.Values{chatAccountField: {otherID}}).Code; got != http.StatusConflict {
		t.Fatalf("stale account status = %d", got)
	}
	empty := NewWithConfig(Config{Token: testToken, Speech: &fakeSpeech{}})
	if got := accountPost(empty, speechPath, url.Values{chatAccountField: {"a"}}).Code; got != http.StatusBadRequest {
		t.Fatalf("missing account status = %d", got)
	}
}

func TestChatAutoReadOverride(t *testing.T) {
	speech := &fakeSpeech{}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: "a"}},
		Chats:    &fakeChatService{},
		Speech:   speech,
	})
	page := accountRequest(handler, http.MethodGet, "/chats?peer=%40team&account=a", "a", nil).Body.String()
	if !strings.Contains(page, "Pause auto-read in this chat") {
		t.Fatal("chat tools missing pause auto-read button")
	}
	form := url.Values{chatAccountField: {"a"}, chatPeerField: {testPeer}, actionField: {"pause"}}
	if rec := accountRequest(handler, http.MethodPost, autoReadPath, "a", form); rec.Code != http.StatusSeeOther || !slices.Equal(speech.get("a").MutedPeers, []string{testPeer}) {
		t.Fatalf("pause status = %d, %+v", rec.Code, speech.get("a"))
	}
	page = accountRequest(handler, http.MethodGet, "/chats?peer=%40team&account=a", "a", nil).Body.String()
	if !strings.Contains(page, "Resume auto-read in this chat") {
		t.Fatal("chat tools missing resume auto-read button")
	}
	form.Set(actionField, "resume")
	if rec := accountRequest(handler, http.MethodPost, autoReadPath, "a", form); rec.Code != http.StatusSeeOther || len(speech.get("a").MutedPeers) != 0 {
		t.Fatalf("resume status = %d, %+v", rec.Code, speech.get("a"))
	}
	form.Set(actionField, "bogus")
	if rec := accountRequest(handler, http.MethodPost, autoReadPath, "a", form); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid action status = %d", rec.Code)
	}
	form.Set(actionField, "pause")
	form.Set(chatPeerField, " ")
	if rec := accountRequest(handler, http.MethodPost, autoReadPath, "a", form); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank peer status = %d", rec.Code)
	}
	form.Set(chatPeerField, testPeer)
	form.Set(chatAccountField, otherID)
	if rec := accountRequest(handler, http.MethodPost, autoReadPath, "a", form); rec.Code != http.StatusConflict {
		t.Fatalf("stale account status = %d", rec.Code)
	}
	unavailable := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: "a"}}, Chats: &fakeChatService{}})
	if rec := accountRequest(unavailable, http.MethodPost, autoReadPath, "a", form); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable status = %d", rec.Code)
	}
}

type watchOnceChats struct {
	fakeChatService

	message *Message
}

func (w *watchOnceChats) Watch(ctx context.Context, _, _ string, deliver func(context.Context, Message)) error {
	if w.message != nil {
		deliver(ctx, *w.message)
	}
	return nil
}

type recordingReader struct {
	texts chan string
}

func (r *recordingReader) Read(text string) error {
	r.texts <- text
	return nil
}

func (r *recordingReader) Stop() error { return nil }

func TestAutoReadIncoming(t *testing.T) {
	reader := &recordingReader{texts: make(chan string, 1)}
	handler := NewWithConfig(Config{
		Token:    testToken,
		Accounts: []Account{{ID: "a"}},
		Chats:    &watchOnceChats{message: &Message{ID: 1, Text: "  Hello there  ", Date: "12:00"}},
		Speech:   &fakeSpeech{values: map[string]SpeechSettings{"a": {AutoRead: true}}},
		Reader:   reader,
	})
	response := withSession(t, handler, "/chats/events?peer=%40team&account=a")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Hello there") {
		t.Fatalf("stream = %d %s", response.Code, response.Body.String())
	}
	select {
	case text := <-reader.texts:
		if text != "Hello there" {
			t.Fatalf("auto-read text = %q", text)
		}
	case <-time.After(time.Second):
		t.Fatal("auto-read did not speak")
	}
}

func TestAutoReadSkips(t *testing.T) {
	for _, tc := range []struct {
		name     string
		message  Message
		settings SpeechSettings
	}{
		{"outgoing", Message{ID: 1, Text: "mine", Out: true}, SpeechSettings{AutoRead: true}},
		{"deleted", Message{ID: 1, Text: "gone", Deleted: true}, SpeechSettings{AutoRead: true}},
		{"blank", Message{ID: 1, Text: "   "}, SpeechSettings{AutoRead: true}},
		{"disabled", Message{ID: 1, Text: "quiet"}, SpeechSettings{}},
		{"muted", Message{ID: 1, Text: "muted"}, SpeechSettings{AutoRead: true, MutedPeers: []string{testPeer}}},
	} {
		reader := &recordingReader{texts: make(chan string, 1)}
		message := tc.message
		handler := NewWithConfig(Config{
			Token:    testToken,
			Accounts: []Account{{ID: "a"}},
			Chats:    &watchOnceChats{message: &message},
			Speech:   &fakeSpeech{values: map[string]SpeechSettings{"a": tc.settings}},
			Reader:   reader,
		})
		withSession(t, handler, "/chats/events?peer=%40team&account=a")
		select {
		case text := <-reader.texts:
			t.Fatalf("%s auto-read %q", tc.name, text)
		case <-time.After(150 * time.Millisecond):
		}
	}
}
