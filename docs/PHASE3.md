# Phase 3 — chats, history and sending

Status: partial. The headless messaging core and CLI exist; the accessible chat UI and live
receive loop are next.

## Implemented

- `internal/telegram/messaging.go`:
  - `SendText(ctx, Config, peer, text)` sends Markdown-free text through gotd;
  - `History(ctx, Config, peer, limit)` reads recent messages;
  - peer references `me`, `@username`, `user:<id>`, `chat:<id>` and `channel:<id>`;
  - access hashes are resolved through `ContactsResolveUsername` or `ChannelsGetChannels`.
- `cmd/morse send -peer <peer> -text-file <file>` and
  `cmd/morse history -peer <peer> -limit <n>`.
- Tests cover peer parsing, message validation, limit validation and unsupported references.
- README and `morse help` document both commands.

## Not implemented

- Live receive/update loop and reconnect behavior.
- Accessible chat list, conversation view, focus restore, pagination and date separators.
- Reply, forward, edit, delete, reactions, folders, pins, mute state and unread counts.
- Media, files, voice notes, upload/download progress and search.
- Live end-to-end proof with a dedicated test account.

## Evidence

- `go test -count=1 ./...` passes.
- `go vet ./...` and `golangci-lint run` pass.
- No live Telegram send/receive evidence yet; do not mark Phase 3 complete until the manual
  proof in [BACKLOG.md](BACKLOG.md) is recorded.
