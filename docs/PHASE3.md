# Phase 3 — chats, history and sending

Status: partial. The headless messaging core, CLI, and a basic accessible chat list,
conversation view and send form exist; the live receive loop and richer message actions are next.

## Implemented

- `internal/telegram/messaging.go`:
  - `SendText(ctx, Config, peer, text)` sends Markdown-free text through gotd;
  - `History(ctx, Config, peer, limit)` reads recent messages;
  - peer references `me`/`self` and `@username`; numeric `user:`/`chat:`/`channel:`
    forms are planned but not implemented yet.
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
- Older pages load with `?before=<message-id>`; the latest page attaches the live stream and an
  older page offers a return link instead.
- A conversation opens an SSE stream (`/chats/events`) backed by Telegram's update handler.
  New messages for the selected peer are appended into a polite live region.

## Not implemented

- Reconnect and backoff behavior for the update stream.
- Update-gap recovery (`UpdatesTooLong`) and edited/deleted message events.
- Accessible chat list, conversation view, focus restore, pagination and date separators.
- Reply, forward, edit, delete, reactions, folders, pins, mute state and unread counts.
- Media, files, voice notes, upload/download progress and search.
- Live end-to-end proof with a dedicated test account.

## Evidence

- `go test -count=1 ./...` passes.
- `go vet ./...` and `golangci-lint run` pass.
- No live Telegram send/receive evidence yet; do not mark Phase 3 complete until the manual
  proof in [BACKLOG.md](BACKLOG.md) is recorded.
