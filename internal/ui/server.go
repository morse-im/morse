// Package ui serves the MORSE HTML interface.
package ui

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/morse-im/morse/web/static"
	"github.com/morse-im/morse/web/templates"
)

var liveStreams = make(chan struct{}, 32)

// Account is one locally known Telegram account.
type Account struct {
	ID          string
	DisplayName string
	Username    string
	LastUsed    string
}

// Chat is one dialog shown in the chat list.
type Chat struct {
	Cursor string // Opaque continuation on the last dialog, empty at the end.
	Peer   string
	Title  string
	Kind   string
	Unread int
}

// Message is one message shown in a conversation.
type Message struct {
	Author, Attachment  string
	Deleted             bool
	Downloadable, Voice bool
	ID                  int
	Out                 bool
	Text                string
	Date                string
	Day                 string
}

// AccountRemover removes a local account and its session metadata.
type AccountRemover interface {
	RemoveAccount(ctx context.Context, accountID string) error
}

// AccountSignOut revokes a Telegram session and removes the local account.
type AccountSignOut interface {
	SignOut(ctx context.Context, accountID string) error
}

// ChatService is the Telegram-facing boundary used by the HTML UI. Tests use
// a fake implementation; production wires the gotd adapter.
type ChatService interface {
	Dialogs(ctx context.Context, accountID string) ([]Chat, error)
	History(ctx context.Context, accountID, peer string, limit int) ([]Message, error)
	HistoryBefore(ctx context.Context, accountID, peer string, limit, beforeID int) ([]Message, error)
	Send(ctx context.Context, accountID, peer, text string) error
	Reply(ctx context.Context, accountID, peer, text string, replyToID int) error
	Watch(ctx context.Context, accountID, peer string, deliver func(context.Context, Message)) error
}

// Config controls the local UI. Token is the per-process session token. When
// it is empty, for example in isolated handler tests, the token check is off.
type Config struct {
	Token    string
	Accounts []Account
	Chats    ChatService
	Remover  AccountRemover
	SignOut  AccountSignOut
	Privacy  PrivacySettingsStore
	Speech   SpeechSettingsStore
	Reader   ReadAloud
}

// New returns the handler used by tests and by callers that do not need a
// session token.
func New() http.Handler {
	return NewWithConfig(Config{})
}

// NewWithConfig returns the application handler used by the browser and Wails
// shells.
func NewWithConfig(cfg Config) http.Handler {
	cfg.Accounts = slices.Clone(cfg.Accounts)
	reg := &accountRegistry{cfg: cfg, streams: make(map[*accountStream]struct{})}
	mux := http.NewServeMux()
	registerReadAloud(mux, cfg.Reader)
	registerUploads(mux, reg)
	mux.HandleFunc("GET /chats/audio", reg.audio)
	mux.HandleFunc("GET /chats/edits", func(w http.ResponseWriter, r *http.Request) { messageEdits(w, r, reg.snapshot()) })
	mux.HandleFunc("POST /chats/auto-read", reg.setChatAutoRead)
	mux.HandleFunc("POST /chats/download", reg.downloadMessage)
	mux.HandleFunc("POST /chats/voice", reg.sendVoiceNote)
	mux.HandleFunc("POST /chats/mark-read", func(w http.ResponseWriter, r *http.Request) { markRead(w, r, reg.snapshot()) })
	mux.HandleFunc("GET /chats/bot-commands", func(w http.ResponseWriter, r *http.Request) { botCommands(w, r, reg.snapshot()) })
	mux.HandleFunc("POST /chats/options", func(w http.ResponseWriter, r *http.Request) { dialogOptions(w, r, reg.snapshot()) })
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /accounts", func(w http.ResponseWriter, r *http.Request) {
		accountsPage(w, r, reg.snapshot())
	})
	mux.HandleFunc("POST /accounts/select", func(w http.ResponseWriter, r *http.Request) {
		selectAccount(w, r, reg.snapshot())
	})
	mux.HandleFunc("POST /accounts/remove", reg.removeAccount)
	mux.HandleFunc("POST /accounts/logout", reg.signOutAccount)
	mux.HandleFunc("POST /accounts/privacy", reg.savePrivacy)
	mux.HandleFunc("POST /accounts/speech", reg.saveSpeech)
	mux.HandleFunc("GET /chats", func(w http.ResponseWriter, r *http.Request) {
		chatsPage(w, r, reg.snapshot(), "")
	})
	mux.HandleFunc("GET /chats/dialogs", func(w http.ResponseWriter, r *http.Request) {
		dialogFragment(w, r, reg.snapshot())
	})
	mux.HandleFunc("GET /chats/conversation", func(w http.ResponseWriter, r *http.Request) { conversationFragment(w, r, reg.snapshot()) })
	mux.HandleFunc("POST /chats/send", func(w http.ResponseWriter, r *http.Request) {
		sendChatMessage(w, r, reg.snapshot())
	})
	mux.HandleFunc("POST /chats/action", reg.messageAction)
	mux.HandleFunc("GET /chats/draft", reg.draft)
	mux.HandleFunc("POST /chats/draft", reg.draft)
	mux.HandleFunc("POST /chats/search", func(w http.ResponseWriter, r *http.Request) { searchMessages(w, r, reg.snapshot()) })
	mux.HandleFunc("GET /chats/events", reg.events)
	mux.HandleFunc("GET /demo/live", livePage)
	mux.HandleFunc("GET /demo/events", liveEvents)
	mux.HandleFunc("GET /{path...}", notFound)

	assets, err := fs.Sub(static.FS, ".")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))

	return securityHeaders(requireSession(cfg.Token, mux))
}

const (
	sessionCookie = "morse_session"
	accountCookie = "morse_account"
)

func tokensEqual(left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}

func writeJSON(w http.ResponseWriter, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "Could not encode response.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(data, '\n'))
}

func validCSRF(r *http.Request, token string) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead ||
		tokensEqual(r.Header.Get("X-Morse-Csrf"), token) || tokensEqual(r.FormValue("csrf"), token)
}

func requireSession(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if queryToken := r.URL.Query().Get("token"); queryToken != "" {
			if !tokensEqual(queryToken, token) {
				http.Error(w, "invalid session", http.StatusUnauthorized)
				return
			}
			http.SetCookie(w, &http.Cookie{ //nolint:gosec // loopback HTTP cannot use Secure.
				Name:     sessionCookie,
				Value:    token,
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})
			target := *r.URL
			query := target.Query()
			query.Del("token")
			target.RawQuery = query.Encode()
			http.Redirect(w, r, target.String(), http.StatusSeeOther) //nolint:gosec // same-origin path, token removed.
			return
		}
		cookie, err := r.Cookie(sessionCookie)
		if err != nil || !tokensEqual(cookie.Value, token) {
			http.Error(w, "open the URL printed by the server", http.StatusUnauthorized)
			return
		}
		if !validCSRF(r, token) {
			http.Error(w, "invalid CSRF token", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type accountStream struct {
	account string
	cancel  context.CancelFunc
}

type accountRegistry struct {
	mu       sync.Mutex
	removeMu sync.Mutex
	cfg      Config
	streams  map[*accountStream]struct{}
}

func (reg *accountRegistry) snapshot() Config {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	return reg.cfg
}

func (reg *accountRegistry) events(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithCancel(r.Context())
	r = r.WithContext(ctx)
	// Register and snapshot together so removal cannot miss a new stream.
	reg.mu.Lock()
	cfg := reg.cfg
	stream := &accountStream{account: activeAccount(r, cfg.Accounts), cancel: cancel}
	reg.streams[stream] = struct{}{}
	reg.mu.Unlock()
	defer func() {
		cancel()
		reg.mu.Lock()
		delete(reg.streams, stream)
		reg.mu.Unlock()
	}()
	chatEvents(w, r, cfg)
}

func (reg *accountRegistry) forget(id string) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	for stream := range reg.streams {
		if stream.account == id {
			stream.cancel()
		}
	}
	// Published slices are immutable while earlier requests finish.
	reg.cfg.Accounts = slices.DeleteFunc(slices.Clone(reg.cfg.Accounts), func(account Account) bool { return account.ID == id })
}

func activeAccount(r *http.Request, accounts []Account) string {
	cookie, err := r.Cookie(accountCookie)
	if err == nil {
		for _, account := range accounts {
			if account.ID == cookie.Value {
				return account.ID
			}
		}
	}
	if len(accounts) == 0 {
		return ""
	}
	return accounts[0].ID
}

func accountsPage(w http.ResponseWriter, r *http.Request, cfg Config) {
	active := activeAccount(r, cfg.Accounts)
	canPrivacy := active != "" && cfg.Privacy != nil
	var privacy templates.PrivacySettings
	if canPrivacy {
		stored, err := cfg.Privacy.Privacy(r.Context(), active)
		if err != nil {
			http.Error(w, "could not load privacy settings", http.StatusInternalServerError)
			return
		}
		privacy = templates.PrivacySettings{GhostMode: stored.GhostMode}
	}
	canSpeech := active != "" && cfg.Speech != nil
	var speech templates.SpeechSettings
	if canSpeech {
		stored, err := cfg.Speech.Speech(r.Context(), active)
		if err != nil {
			http.Error(w, "could not load speech settings", http.StatusInternalServerError)
			return
		}
		speech = templates.SpeechSettings{AutoRead: stored.AutoRead}
	}
	renderHTML(r.Context(), w, templates.Accounts(accountViews(cfg.Accounts), active, cfg.Token, cfg.SignOut != nil, canPrivacy, privacy, canSpeech, speech))
}

func (reg *accountRegistry) removeAccount(w http.ResponseWriter, r *http.Request) {
	reg.removeMu.Lock()
	defer reg.removeMu.Unlock()
	cfg := reg.snapshot()
	active, ok := accountActionTarget(w, r, cfg, cfg.Remover != nil, "account removal is unavailable")
	if !ok {
		return
	}
	err := cfg.Remover.RemoveAccount(r.Context(), active)
	if err != nil {
		http.Error(w, "could not remove the local account", http.StatusInternalServerError)
		return
	}
	reg.finishAccountAction(w, r, active)
}

func (reg *accountRegistry) signOutAccount(w http.ResponseWriter, r *http.Request) {
	reg.removeMu.Lock()
	defer reg.removeMu.Unlock()
	cfg := reg.snapshot()
	active, ok := accountActionTarget(w, r, cfg, cfg.SignOut != nil, "account sign-out is unavailable")
	if !ok {
		return
	}
	err := cfg.SignOut.SignOut(r.Context(), active)
	if err != nil {
		http.Error(w, "could not sign out the account on Telegram", http.StatusBadGateway)
		return
	}
	reg.finishAccountAction(w, r, active)
}

func accountActionTarget(w http.ResponseWriter, r *http.Request, cfg Config, available bool, unavailable string) (string, bool) {
	if !available {
		http.Error(w, unavailable, http.StatusServiceUnavailable)
		return "", false
	}
	active := activeAccount(r, cfg.Accounts)
	if active == "" {
		http.Error(w, "no active account", http.StatusBadRequest)
		return "", false
	}
	if r.PostFormValue("account") != active {
		http.Error(w, "Account changed. Reopen accounts.", http.StatusConflict)
		return "", false
	}
	if r.PostFormValue("confirm") != formYes {
		http.Error(w, "confirmation is required", http.StatusBadRequest)
		return "", false
	}
	return active, true
}

func (reg *accountRegistry) finishAccountAction(w http.ResponseWriter, r *http.Request, active string) {
	reg.forget(active)
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // loopback HTTP cannot use Secure.
		Name: accountCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func selectAccount(w http.ResponseWriter, r *http.Request, cfg Config) {
	selected := r.FormValue("account")
	for _, account := range cfg.Accounts {
		if account.ID != selected {
			continue
		}
		http.SetCookie(w, &http.Cookie{ //nolint:gosec // loopback HTTP cannot use Secure.
			Name:     accountCookie,
			Value:    account.ID,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})
		http.Redirect(w, r, "/chats", http.StatusSeeOther)
		return
	}
	http.Error(w, "unknown account", http.StatusBadRequest)
}

func renderHTML(ctx context.Context, w http.ResponseWriter, component templ.Component) {
	var body bytes.Buffer
	err := component.Render(ctx, &body)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = body.WriteTo(w)
}

func accountViews(accounts []Account) []templates.Account {
	view := make([]templates.Account, 0, len(accounts))
	for _, account := range accounts {
		view = append(view, templates.Account{
			ID:          account.ID,
			DisplayName: account.DisplayName,
			Username:    account.Username,
			LastUsed:    account.LastUsed,
		})
	}
	return view
}

func ghostMode(ctx context.Context, cfg Config, account string) bool {
	if cfg.Privacy == nil || account == "" {
		return false
	}
	settings, err := cfg.Privacy.Privacy(ctx, account)
	return err == nil && settings.GhostMode
}

func chatsPage(w http.ResponseWriter, r *http.Request, cfg Config, message string) {
	active := activeAccount(r, cfg.Accounts)
	view := templates.ChatsView{
		Accounts:         accountViews(cfg.Accounts),
		Active:           active,
		CSRF:             cfg.Token,
		ServiceAvailable: cfg.Chats != nil,
		Error:            message,
		GhostMode:        ghostMode(r.Context(), cfg, active),
	}
	if cfg.Chats == nil {
		view.Error = "Chat service is unavailable. Set MORSE_API_ID, MORSE_API_HASH and the archive key, then restart."
		renderHTML(r.Context(), w, templates.Chats(view))
		return
	}
	if active == "" {
		view.Error = "No local account is selected. Sign in with morse login first."
		renderHTML(r.Context(), w, templates.Chats(view))
		return
	}
	dialogs, err := cfg.Chats.Dialogs(r.Context(), active)
	if err != nil {
		view.Error = "Could not load chats. Check the network and the account session."
		renderHTML(r.Context(), w, templates.Chats(view))
		return
	}
	view.Chats, view.Cursor = chatRows(dialogs)
	query := r.URL.Query()
	peer := strings.TrimSpace(query.Get("peer"))
	if peer != "" {
		before, _ := strconv.Atoi(query.Get("before"))
		if before < 0 {
			before = 0
		}
		replyTo, _ := strconv.Atoi(query.Get("reply-to"))
		if replyTo < 0 {
			replyTo = 0
		}
		if query.Get("topics") == "1" {
			loadTopics(r.Context(), &view, cfg, active, peer)
			renderHTML(r.Context(), w, templates.Chats(view))
			return
		}
		topicID, ok := parseTopicID(query.Get("topic"))
		if !ok {
			http.Error(w, "invalid topic", http.StatusBadRequest)
			return
		}
		loadConversation(r.Context(), &view, cfg, active, peer, before, replyTo, topicID, dialogs)
	}
	renderHTML(r.Context(), w, templates.Chats(view))
}

type dialogPager interface {
	MoreDialogs(ctx context.Context, accountID, after string) ([]Chat, error)
}

func dialogFragment(w http.ResponseWriter, r *http.Request, cfg Config) {
	pager, ok := cfg.Chats.(dialogPager)
	if !ok {
		http.Error(w, "Dialog continuation unavailable", http.StatusServiceUnavailable)
		return
	}
	active := activeAccount(r, cfg.Accounts)
	query := r.URL.Query()
	if active == "" || query.Get("account") != active {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	after := query.Get("after")
	if after == "" {
		http.Error(w, "missing cursor", http.StatusBadRequest)
		return
	}
	dialogs, err := pager.MoreDialogs(r.Context(), active, after)
	if err != nil {
		http.Error(w, "Could not load more chats.", http.StatusBadGateway)
		return
	}
	rows, cursor := chatRows(dialogs)
	renderHTML(r.Context(), w, templates.DialogList(rows, cursor))
}

func chatRows(dialogs []Chat) ([]templates.Chat, string) {
	if len(dialogs) == 0 {
		return nil, ""
	}
	rows := make([]templates.Chat, 0, len(dialogs))
	for _, dialog := range dialogs {
		href := ""
		if dialog.Peer != "" {
			href = "/chats?peer=" + url.QueryEscape(dialog.Peer)
		}
		rows = append(rows, templates.Chat{
			Title: dialog.Title, Kind: dialog.Kind, Unread: dialog.Unread, Href: href,
		})
	}
	return rows, dialogs[len(dialogs)-1].Cursor
}

const historyBatch = 50

func conversationFragment(w http.ResponseWriter, r *http.Request, cfg Config) {
	active, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	query := r.URL.Query()
	if query.Get("account") != active {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	var before int
	if query.Has("before") {
		id, err := strconv.ParseInt(query.Get("before"), 10, 32)
		if err != nil || id <= 0 {
			http.Error(w, "invalid cursor", http.StatusBadRequest)
			return
		}
		before = int(id)
	}
	topicID, ok := parseTopicID(query.Get("topic"))
	if !ok {
		http.Error(w, "invalid topic", http.StatusBadRequest)
		return
	}
	view := templates.ChatsView{Active: active, CSRF: cfg.Token}
	loadConversation(r.Context(), &view, cfg, active, peer, before, 0, topicID, nil)
	if view.Error != "" {
		http.Error(w, view.Error, http.StatusBadGateway)
		return
	}
	renderHTML(r.Context(), w, templates.Conversation(view))
}

func finishSend(w http.ResponseWriter, r *http.Request, cfg Config, peer string, topicID int, err error) {
	const failure = "Message was not sent. Check the network and the account session."
	if r.Header.Get("X-Morse-Chat") == "inline" {
		if err != nil {
			http.Error(w, failure, http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err != nil {
		chatsPage(w, r, cfg, failure)
		return
	}
	target := "/chats?peer=" + url.QueryEscape(peer)
	if topicID > 0 {
		target += "&topic=" + strconv.Itoa(topicID)
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func loadConversation(ctx context.Context, view *templates.ChatsView, cfg Config, active, peer string, before, replyTo, topicID int, dialogs []Chat) {
	setConversationHeading(view, peer, dialogs)
	topicService, hasTopics := cfg.Chats.(TopicService)
	if !applyTopicContext(ctx, view, topicService, hasTopics, active, peer, topicID) {
		return
	}
	messages, err := conversationMessages(ctx, cfg, active, peer, before, topicID, topicService)
	if err != nil {
		view.Error = "Could not load this conversation. Check the peer and the account session."
		return
	}
	if len(messages) > historyBatch {
		messages = messages[len(messages)-historyBatch:]
		setOlderURL(view, peer, topicID, messages[0].ID)
	}
	if replyTo > 0 {
		view.ReplyTo = strconv.Itoa(replyTo)
	}
	view.Messages = conversationTemplates(messages, active, peer, topicID)
	setConversationLinks(view, active, peer, before, topicID)
	applyConversationSpeech(ctx, view, cfg, active, peer)
}

func setConversationHeading(view *templates.ChatsView, peer string, dialogs []Chat) {
	view.Peer = peer
	view.PeerTitle = peer
	for _, dialog := range dialogs {
		if dialog.Peer == peer {
			view.PeerTitle = dialog.Title
			return
		}
	}
}

func applyTopicContext(ctx context.Context, view *templates.ChatsView, service TopicService, hasTopics bool, active, peer string, topicID int) bool {
	if topicID > 0 {
		if !hasTopics {
			view.Error = "Forum topics are unavailable."
			return false
		}
		view.TopicID = topicID
		view.TopicTitle = "Topic #" + strconv.Itoa(topicID)
		rows, err := service.Topics(ctx, active, peer, historyBatch)
		if err == nil {
			view.TopicTitle = topicLabel(rows, topicID, view.TopicTitle)
		}
	}
	if hasTopics {
		view.TopicsURL = "/chats?peer=" + url.QueryEscape(peer) + "&topics=1"
	}
	return true
}

func topicLabel(rows []Topic, topicID int, fallback string) string {
	for _, row := range rows {
		if row.ID == topicID {
			return row.Title
		}
	}
	return fallback
}

func conversationMessages(ctx context.Context, cfg Config, active, peer string, before, topicID int, service TopicService) ([]Message, error) {
	switch {
	case topicID > 0:
		return service.TopicHistory(ctx, active, peer, topicID, historyBatch+1, before)
	case before > 0:
		return cfg.Chats.HistoryBefore(ctx, active, peer, historyBatch+1, before)
	default:
		return cfg.Chats.History(ctx, active, peer, historyBatch+1)
	}
}

func setOlderURL(view *templates.ChatsView, peer string, topicID, firstID int) {
	view.OlderURL = fmt.Sprintf("/chats?peer=%s&before=%d", url.QueryEscape(peer), firstID)
	if topicID > 0 {
		view.OlderURL += "&topic=" + strconv.Itoa(topicID)
	}
}

func conversationTemplates(messages []Message, active, peer string, topicID int) []templates.Message {
	items := make([]templates.Message, 0, len(messages))
	for _, item := range messages {
		items = append(items, templates.Message{
			ID:      item.ID,
			Out:     item.Out,
			Deleted: item.Deleted,
			Text:    item.Text, Author: item.Author, Attachment: item.Attachment, Downloadable: item.Downloadable, AudioURL: audioURL(item, active, peer),
			Date:     item.Date,
			Day:      item.Day,
			ReplyURL: replyURLForTopic(peer, topicID, item.ID),
		})
	}
	return items
}

func setConversationLinks(view *templates.ChatsView, active, peer string, before, topicID int) {
	switch {
	case before > 0:
		view.NewerURL = "/chats?peer=" + url.QueryEscape(peer)
		if topicID > 0 {
			view.NewerURL += "&topic=" + strconv.Itoa(topicID)
		}
	case topicID == 0:
		view.SSEURL = "/chats/events?peer=" + url.QueryEscape(peer) + "&account=" + url.QueryEscape(active)
	}
}

func applyConversationSpeech(ctx context.Context, view *templates.ChatsView, cfg Config, active, peer string) {
	settings, speechOK := speechSettingsFor(ctx, cfg, active)
	view.CanSpeech = speechOK
	view.AutoReadMuted = speechOK && slices.Contains(settings.MutedPeers, peer)
}

func replyURL(peer string, messageID int) string {
	return replyURLForTopic(peer, 0, messageID)
}

func replyURLForTopic(peer string, topicID, messageID int) string {
	target := "/chats?peer=" + url.QueryEscape(peer) + "&reply-to=" + strconv.Itoa(messageID)
	if topicID > 0 {
		target += "&topic=" + strconv.Itoa(topicID)
	}
	return target + "#message-text"
}

func sendChatMessage(w http.ResponseWriter, r *http.Request, cfg Config) {
	if cfg.Chats == nil {
		http.Error(w, "chat service is unavailable", http.StatusServiceUnavailable)
		return
	}
	active := activeAccount(r, cfg.Accounts)
	if active == "" {
		http.Error(w, "no account is selected", http.StatusBadRequest)
		return
	}
	peer := strings.TrimSpace(r.FormValue("peer"))
	if r.FormValue("account") != active {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	text := r.FormValue("text")
	if peer == "" {
		http.Error(w, "peer is required", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(text) == "" {
		http.Error(w, "message text is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(text) > 4096 {
		http.Error(w, "message is longer than 4096 characters", http.StatusBadRequest)
		return
	}
	topicID, ok := parseTopicID(r.FormValue("topic"))
	if !ok {
		http.Error(w, "invalid topic", http.StatusBadRequest)
		return
	}
	dispatchText(w, r, cfg, active, peer, text, topicID)
}

func dispatchText(w http.ResponseWriter, r *http.Request, cfg Config, active, peer, text string, topicID int) {
	raw := r.FormValue("reply-to")
	id, err := strconv.ParseInt(raw, 10, 32)
	if raw != "" && (err != nil || id <= 0) {
		http.Error(w, "invalid reply", http.StatusBadRequest)
		return
	}
	replyTo := int(id)
	switch {
	case replyTo > 0:
		err = cfg.Chats.Reply(r.Context(), active, peer, text, replyTo)
	case topicID > 0:
		service, ok := cfg.Chats.(TopicService)
		if !ok {
			http.Error(w, "forum topics are unavailable", http.StatusServiceUnavailable)
			return
		}
		err = service.SendTopic(r.Context(), active, peer, text, topicID)
	default:
		err = cfg.Chats.Send(r.Context(), active, peer, text)
	}
	finishSend(w, r, cfg, peer, topicID, err)
}

func chatStreamTarget(w http.ResponseWriter, r *http.Request, cfg Config) (string, string, bool) {
	if cfg.Chats == nil {
		http.Error(w, "chat service is unavailable", http.StatusServiceUnavailable)
		return "", "", false
	}
	active := activeAccount(r, cfg.Accounts)
	peer := strings.TrimSpace(r.URL.Query().Get("peer"))
	if active == "" || peer == "" {
		http.Error(w, "account and peer are required", http.StatusBadRequest)
		return "", "", false
	}
	if account := r.URL.Query().Get("account"); account != "" && account != active {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return "", "", false
	}
	return active, peer, true
}

func chatEvents(w http.ResponseWriter, r *http.Request, cfg Config) {
	active, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	var writeMu sync.Mutex
	closed := false
	err := cfg.Chats.Watch(r.Context(), active, peer, func(ctx context.Context, message Message) {
		writeMu.Lock()
		deliver := !closed && r.Context().Err() == nil
		if deliver {
			writeChatEvent(ctx, w, flusher, message, active, peer)
		}
		writeMu.Unlock()
		if deliver {
			autoReadMessage(ctx, cfg, active, peer, message)
		}
	})
	writeMu.Lock()
	defer writeMu.Unlock()
	closed = true
	if err != nil && !errors.Is(err, context.Canceled) {
		_, _ = fmt.Fprint(w, ": stream-error\n\n")
		flusher.Flush()
	}
}

func writeChatEvent(ctx context.Context, w io.Writer, flusher http.Flusher, message Message, account, peer string) {
	var body bytes.Buffer
	err := templates.MessageItem(templates.Message{
		ID:      message.ID,
		Out:     message.Out,
		Deleted: message.Deleted,
		Text:    message.Text, Author: message.Author, Attachment: message.Attachment, Downloadable: message.Downloadable,
		AudioURL: audioURL(message, account, peer),
		Date:     message.Date,
		Day:      message.Day,
		ReplyURL: replyURL(peer, message.ID),
	}).Render(ctx, &body)
	if err != nil {
		return
	}
	payload := strings.NewReplacer("\n", "&#10;", "\r", "&#13;").Replace(body.String())
	_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
	flusher.Flush()
}

func home(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	err := templates.Home().Render(r.Context(), &body)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = body.WriteTo(w)
}

func livePage(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	err := templates.Live().Render(r.Context(), &body)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = body.WriteTo(w)
}

const liveMessageCount = 3

func notFound(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	err := templates.NotFound().Render(r.Context(), &body)
	if err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = body.WriteTo(w)
}

func liveEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}

	select {
	case liveStreams <- struct{}{}:
		defer func() { <-liveStreams }()
	default:
		http.Error(w, "too many live streams", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	_, err := fmt.Fprint(w, "retry: 3600000\n\n")
	if err != nil {
		return
	}
	flusher.Flush()

	lastID := parseLastEventID(r.Header.Get("Last-Event-ID"))
	for number := lastID + 1; number <= liveMessageCount; number++ {
		if r.Context().Err() != nil {
			return
		}
		if !sendLiveMessage(w, flusher, number) {
			return
		}
	}
}

func parseLastEventID(value string) int {
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0
	}
	lastID := int(parsed)
	if lastID < 0 {
		return 0
	}
	if lastID > liveMessageCount {
		return liveMessageCount
	}
	return lastID
}

func sendLiveMessage(w http.ResponseWriter, flusher http.Flusher, number int) bool {
	now := time.Now()
	_, err := fmt.Fprintf( //nolint:gosec // all interpolated values are generated, not user input.
		w,
		"id: %d\ndata: <li><p class=\"meta\"><span class=\"author\">MORSE</span> <time datetime=\"%s\">%s</time></p><p>Live message %d. This update arrived through Server-Sent Events.</p></li>\n\n",
		number, now.UTC().Format(time.RFC3339), now.Format("15:04"), number,
	)
	if err != nil {
		return false
	}
	flusher.Flush()
	return true
}

func isLoopbackHost(hostport string) bool {
	host := hostport
	parsed, _, err := net.SplitHostPort(hostport)
	if err == nil {
		host = parsed
	}
	host = strings.Trim(host, "[]")
	host = strings.TrimSuffix(host, ".")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "invalid host", http.StatusMisdirectedRequest)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; media-src 'self' blob:; connect-src 'self'; font-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
