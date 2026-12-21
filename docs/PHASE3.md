# Phase 3 — chats, history and sending

Status: partial. The local workspace, message actions, search, drafts, media and forum topic
browsing/sending exist. Live Telegram verification, folders, topic-scoped live updates and
search, and non-forum reply threads remain open.

## Continuous conversations

Both shells open `/chats`. Filter recent chats by title and use the arrow keys and Enter to open one.
Scrolling or pressing Down at the end requests more dialogs. Pinned repeats are skipped.
The dialog list stays mounted while the selected conversation changes. In a narrow window Escape
returns to the list. F1 opens keyboard help. The editor saves draft text and the reply target
locally in the encrypted database for each account and chat. Saved drafts survive reloads.

- Enter sends by default. Clear **Send with Enter** to use Enter for line breaks. Ctrl+Enter
  always sends and Shift+Enter adds a line. This preference resets on reload.
- Alt+Up moves from the composer to the latest message. Use Up and Down to read, Enter to
  reply and Escape to cancel a reply. The history region also accepts Up and Home.
- Scrolling up prepends earlier rows while preserving the existing message position. The
  live stream stays connected. **Jump to latest** returns to the end.
- The server requests one extra message to detect more history. The browser merges rows by
  message ID and announces incoming additions separately from older rows. On reconnect the
  browser requests older batches until it reaches the last known boundary or runs out of
  available history. If a request fails, the next reconnect retries from the same boundary.
  Recovered rows produce one count. Missing archive data and remote edits still require
  reconciliation. Without scripts, ordinary links and form submissions remain available.
- Incoming rows announce the chat title, author when available, time and text in the separate
  polite log. Local fixtures drive the browser checks; run `python scripts/chat-smoke/smoke.py`
  with Python Playwright and Edge or Chromium. Check speech manually with NVDA and Narrator.

## Search and message actions

Use **Search chat** in the conversation header to search Telegram messages in the current chat.
Use Up and Down to browse results, **More results** to fetch another page, Enter to jump to a
message and Escape to close search. The recent chat filter only matches chat titles.

On a message, choose **Actions** or press Shift+F10 or the context menu key. The dialog offers
edit, forward, react and delete. Check the destination before forwarding and review
**Delete for everyone** before confirming deletion. Telegram permissions apply. Reactions are
shown on the message row when available. The dialog also exposes **Show edit history** for
archived versions and **Read aloud from here** to send the selected and following loaded
messages to Prism.

## Chat tools

Expand **Chat tools** in the conversation header to access these controls.

- **Mark chat as read** sends a read request to Telegram and clears the badge on success.
- **Chat options** lets you pin, unpin, mute or unmute the chat.
- **Read focused message aloud** uses Prism. Press Alt+R on a message to read its text or
  Alt+Shift+R in the conversation to stop speech. See [Prism](PRISM.md).
- **Bot commands** lists available commands for supported peers. Choosing one inserts it into
  the draft. Review it and send it from the editor.
- Choose a **Document** and select **Send document**. The UI shows progress and offers
  **Cancel upload**. Check the chat before retrying if delivery is uncertain.
- **Record voice note** captures up to one minute from the microphone, shows a preview and
  sends the Ogg/Opus voice note. A labelled **Microphone** selector lists audio inputs, remembers
  the chosen device and applies it to capture. Permission and device errors are announced in the
  chat tools.
  Voice messages in history and live updates play through a local authenticated audio URL.
  Received documents expose a **Download** control.

## Forum topics

When the chat service implements topics, the conversation header offers **Forum topics**.
`/chats?peer=<peer>&topics=1` lists topics with titles, unread badge text, pinned and closed
labels, and accessible links to each topic. Errors and unavailable topic services are shown
as alerts; `Back to messages` returns to the conversation.

`/chats?peer=<peer>&topic=<id>` shows **Topic: title** (read from the topic list when
available, otherwise `Topic #id`), loads history through `TopicHistory`, preserves the topic
in Older/Back links and reply links, and includes the hidden topic in the send form. New
top-level topic messages use `SendTopic`; replies to a message use `Reply`. Redirects keep
the topic. The peer-wide live stream is omitted in a topic view so messages from other topics
are not mixed in; topic-scoped live updates and search remain open. Invalid topic IDs return
400; an unsupported service returns 503 for topic sends and an announced error for views.

## Implemented

- `internal/telegram/messaging.go`: `SendText` and `History`; peer references include `me`
  for Saved Messages, `@username` and account-scoped `user:`, `chat:` and `channel:` IDs
  from dialogs.
- `internal/telegram/watch.go` and `pool.go`: one shared connection per account, bounded
  subscriber queues, peer routing and updates (`WatchPeer`), including short updates and
  channel posts.
- `internal/telegram/search.go`, `actions.go`, `dialog_options.go`, `markread.go`,
  `botcommands.go`, `download.go`, `upload.go`, `voicenote.go`, `topics.go`,
  `authors.go` and `media_info.go` back search, edit/delete/forward/react, pin/mute,
  mark-read, bot commands, media transfers, author labels and forum topics.
- `internal/ui` exposes `/chats`, `/chats/dialogs`, `/chats/conversation`, `/chats/send`,
  `/chats/events`, `/chats/draft`, `/chats/search`, `/chats/action`, `/chats/options`,
  `/chats/mark-read`, `/chats/bot-commands`, `/chats/download`, `/chats/upload/{id}`,
  `/chats/voice`, `/chats/audio`, `/chats/edits`, `/chats/auto-read` and
  `/chats/read-aloud`; forum topics use `/chats?peer=...&topics=1` and
  `/chats?peer=...&topic=<id>`. State-changing requests use the session token and CSRF
  checks; account selection comes from the account cookie.
- Successful dialog and message pages are written to encrypted `archived_chats` and
  `archived_messages` tables; schema version 8 adds encrypted `drafts`, `deleted_messages`
  and `message_edits`; a Telegram failure returns locally archived history where available.
- `cmd/morse send -peer <peer> -text-file <file>` and
  `cmd/morse history -peer <peer> -limit <n>` share the same peer rules.
- Browser scenarios cover `smoke.py` (workspace, gap recovery, search), `accessibility.py`
  (keyboard and axe-core), `actions.py`, `drafts.py`, `shortcuts.py`, `playback.py`,
  `voice.py` and `accounts.py`.

## Remaining work

- Durable synchronization after prolonged disconnections, update-gap recovery
  (`UpdatesTooLong`) and live edited/deleted message events.
- Chat folders, live unread counts, topic-scoped live updates/search and non-forum reply
  threads.
- Video notes, media cache limits, offline media and full attachment serving.
- Author names on live updates and position restoration without history overlap.
- Accessible names, roles, announcements and screen-reader notes for every new action.
- Live end-to-end proof with a dedicated test account.

## Evidence

- `go test ./...` and `go vet ./...` pass locally; fixture scenarios drive Edge with
  synthetic data. `internal/ui/topics_test.go` covers topic browsing, topic history and
  paging, topic sends/replies, redirects, validation, errors and unavailable services.
  Screen-reader speech (NVDA/Narrator) and live Telegram behavior remain manual checks; do not
  mark Phase 3 complete until the proof in [BACKLOG.md](BACKLOG.md) is recorded.
