# Phase 3 — chats, history and sending

Status: partial. The text workspace is available. Live account verification remains open.

## Continuous conversations

Both shells open `/chats`. Filter recent chats by title and use the arrow keys and Enter to open one.
Scrolling or pressing Down at the end requests more dialogs. Pinned repeats are skipped.
The dialog list stays mounted while the selected conversation changes. In a narrow window Escape
returns to the list. Drafts and reply targets survive switching chats within this document only.

- Enter sends by default. Clear **Send with Enter** to use Enter for line breaks. Ctrl+Enter
  always sends and Shift+Enter adds a line. This preference resets on reload.
- Alt+Up moves from the composer to the latest message. Use Up and Down to read, Enter to
  reply and Escape to cancel a reply. The history region also accepts Up and Home.
- Scrolling up prepends earlier rows while preserving the existing message position. The
  live stream stays connected. **Jump to latest** returns to the end.
- The server requests one extra message to detect more history. The browser merges rows by
  message ID and announces incoming additions separately from older rows. Reconnect refreshes
  recent history. Larger gaps still require recovery. Without scripts, ordinary links and
  form submissions remain available.
- The browser test uses synthetic data. Run `python scripts/chat-smoke/smoke.py` with Python
  Playwright and Chromium or Edge installed. Check speech separately with NVDA and Narrator.

## Implemented

- `internal/telegram/messaging.go`:
  - `SendText(ctx, Config, peer, text)` sends Markdown-free text through gotd;
  - `History(ctx, Config, peer, limit)` reads recent messages;
  - peer references include `me` for Saved Messages, `@username` and account-scoped
    `user:`, `chat:` and `channel:` IDs from the dialog list.
- `cmd/morse send -peer <peer> -text-file <file>` and
  `cmd/morse history -peer <peer> -limit <n>`.
- Tests cover required fields, limit validation, unsupported references, dialog mapping and
  message mapping.
- README and `morse help` document both commands.
- `internal/telegram/dialogs.go` adds structured `Dialogs` and `Messages` for the UI.
- The local `/chats` page lists dialogs, opens a conversation through `?peer=@username`, and
  posts a message with the session token and CSRF check. The selected account comes from the
  account-switcher cookie.
- Handler tests use a fake `ChatService` so the HTML flow is verified without network access.
- Text can be sent as a reply through the `reply-to` form field; message rows expose a reply link.
- Successful dialog and message pages are written to encrypted `archived_chats` and
  `archived_messages` tables; a Telegram failure returns the locally archived page.
- Both Telegram and the encrypted archive support exclusive before-ID history reads.
- A conversation opens an SSE stream (`/chats/events`) backed by Telegram's update handler.
  The browser adds incoming text to a separate polite announcement log.

- Local date headings reconcile when rows arrive or earlier history is inserted. The last four
  reading positions can be restored across switches when history overlaps.

## Not implemented

- Durable synchronization after prolonged disconnections.
- Update-gap recovery (`UpdatesTooLong`) and edited/deleted message events.
- Named group authors and restoring positions when recent history no longer overlaps.
- Forward, edit, delete, reactions, folders, pins, mute state and live unread counts.
- Media, files, voice notes, upload/download progress and search.
- Live end-to-end proof with a dedicated test account.

## Evidence

- `go test -count=1 ./...` passes.
- `go vet ./...` and `golangci-lint run` pass.
- No live Telegram send/receive evidence yet; do not mark Phase 3 complete until the manual
  proof in [BACKLOG.md](BACKLOG.md) is recorded.
