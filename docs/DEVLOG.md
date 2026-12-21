# Development log

This log records what changed, why it changed and how it was verified. It is intentionally short;
the commit history and tests carry the details.

## 2026-12-07

### Closed the second blind-review round

- **Why:** four independent whole-repository audits found P2/P3 gaps after the first repair round.
- **What:** linked Prism into the production binary, made speech wait for queued screen-reader
  output, serialized first-open migrations, enforced the resolved loopback address, prevented
  release tags from bypassing tests, restored terminal echo on cancellation, staged Prism updates,
  tightened DLL loading, and corrected the remaining documentation and license drift.
- **Proof:** unit tests, vet, golangci-lint, actionlint, markdownlint, Windows/Linux/macOS builds
  and the Prism dependency-edge check pass; CI run for the previous commit was green.
- **Open:** live Telegram account tests and the NVDA/Narrator manual pass remain user-environment
  work, recorded in [PHASE0.md](PHASE0.md).

### Finished the Phase 1 shell and opened Phase 2

- **Why:** Phase 1 needed an auditable exit checklist, and the user explicitly allowed later
  phases to proceed while Phase 0's live/human blockers remain open.
- **What:** added a labeled main landmark, a styled 404 page, a home link to the live demo and safe
  external-link hints; documented Phase 1 in `docs/PHASE1.md`; added the `accounts` migration,
  `UpsertAccount`/12-account limit, `morse accounts` and `docs/BACKLOG.md`.
- **Proof:** UI and store tests pass; golangci-lint and markdownlint report zero issues.
- **Open:** account switcher UI, per-session token/CSRF and live Telegram credentials.

### Published the organization and repositories

- **Why:** MORSE needed a public home and an English project description before implementation
  could be reviewed by blind users and contributors.
- **What:** created `morse-im`, the `.github` profile repository and the `morse` client
  repository; published README, architecture, accessibility contract, plan, license and community
  files.
- **Proof:** GitHub API reports both repositories public with `main` as the default branch; the
  profile README is served from `morse-im/.github/profile/README.md`.

### Scaffolded the accessible local server

- **Why:** prove the browser-shell model and the accessibility baseline before adding Telegram.
- **What:** added `cmd/morse`, `internal/ui`, templ layout, static CSS and HTTP tests.
- **Proof:** `CGO_ENABLED=0 go vet ./...`, `go test ./...` and `go build ./...` pass; a local
  smoke run returned HTTP 200 for `/` and `/healthz`, with the expected landmarks and skip link.

### Added CI/CD, CodeQL and releases

- **Why:** keep every change verified on the latest supported toolchain and make portable builds
  reproducible.
- **What:** CI on Windows, Linux and macOS; CodeQL; `govulncheck`; Dependabot; GoReleaser for
  Windows amd64 and Linux/macOS amd64/arm64; release documentation. Windows arm64 is excluded
  until Prism ships arm64 DLLs.
- **Proof:** CI and CodeQL are green; `govulncheck` reports no vulnerabilities after moving to Go
  1.27.4; a local GoReleaser snapshot produced five archives and `checksums.txt`; Windows arm64 is
  excluded until Prism ships arm64 DLLs.

### Added the encrypted SQLite archive spike

- **Why:** the local archive must be encrypted at rest without SQLCipher or cgo.
- **What:** added `internal/store` with `gosqlite.org/vfs/crypto` (Adiantum), WAL, migrations
  and a settings table.
- **Proof:** `go test ./internal/store -v` passes; the test requires an open WAL, asserts the
  DB and WAL contain no plaintext, reopens with the right key and rejects a wrong key. Temporary
  file encryption is documented by the VFS but is not directly tested yet.

### Added the pure-Go Opus and Ogg spikes

- **Why:** Telegram voice messages need Opus and an Ogg container without cgo.
- **What:** added `internal/voice` with a 48 kHz mono encoder/decoder and an Ogg/Opus writer.
- **Proof:** `go test ./internal/voice -v` encodes and decodes 50 frames and round-trips an
  Ogg/Opus stream with the expected sample count.

### Spiked Prism through purego

- **Why:** the speech layer must work without cgo, and Prism is the only speech backend.
- **What:** added `internal/speech`, dynamic Prism loading, backend selection, speak/stop/pause/
  resume/rate/volume/voice operations and a Windows integration test.
- **Proof:** `CGO_ENABLED=0 go build ./...` passes; with the Prism 0.18.4 Windows x64 library,
  `go test ./internal/speech -run TestPrismSpeaks -v` passes and reports backend NVDA.

### Made Prism honest about backend capabilities

- **Why:** NVDA supports speaking and braille but returns `NOT_IMPLEMENTED` for rate, volume,
  pause, speaking state and voice enumeration. Showing those controls as if they worked would be
  a broken accessibility promise.
- **What:** query `prism_backend_get_features`, gate every optional call behind its feature bit,
  return a typed `ErrNotImplemented`, route screen-reader speech through
  `prism_backend_output`, and enumerate voices through a safe `**byte` out-parameter.
- **Proof:** the real Prism 0.18.4 NVDA smoke test reports `screen reader=true`,
  `features=0x1000000000000b5`, skips voice enumeration gracefully and still speaks. Unit tests
  cover `cString` and the typed error; `go vet` and `checkptr` accept the pointer path.

### Scoped CI by changed paths

- **Why:** docs-only and workflow-only changes should not pay for a three-OS Go matrix, and
  path-filtered required checks must not leave pull requests pending.
- **What:** a `detect changes` job feeds code, docs and workflow filters; `CI gate` is the
  single required check and now asserts that every job expected for the event actually succeeded.
  CodeQL ignores docs and dependency review runs only for dependency files.
- **Proof:** docs/workflow-only run `47797170913` skipped the Go jobs and passed. Manual run
  `47797435506` exposed a bug: dependent jobs inherited the skipped `changes` job, so the whole
  suite was skipped and the gate stayed green. The workflow now uses `always()` and the gate
  checks expected results. Manual run `47803022950` then exposed a real race/checkptr failure in
  `internal/telegram`; the modernc gcflags were added. Run `47804795163` then ran the full
  schedule-style suite on all three OSes and the gate passed. `actionlint` and
  `markdownlint-cli2` report zero issues.

### Proved htmx SSE in a real browser

- **Why:** markup tests cannot prove that htmx opens the EventSource, swaps each message and
  leaves focus alone.
- **What:** loaded `/demo/live` in Chromium, captured the `/demo/events` fetch, and focused the
  return link before new messages arrived. The demo now sends three finite events with ids and
  honors `Last-Event-ID`.
- **Proof:** messages appended as list items; `role="log"`, `aria-live="polite"` and
  `hx-ext="sse"` remained; focus stayed on the link. Screen-reader announcement is still manual.

### Bundled Prism and added the security/a11y fixes

- **Why:** a portable build cannot ask users to install five DLLs; the terminal echoed 2FA
  passwords; SQLite temp tables could bypass the crypto VFS; the server accepted non-loopback
  binds and arbitrary Host headers; the live demo never stopped or resumed safely.
- **What:** embedded Prism 0.18.4 with a versioned cache/extractor and update script; switched
  code/password prompts to `term.ReadPassword`; forced `temp_store=MEMORY`; validated account
  IDs; enforced loopback bind/Host and HTTP timeouts; capped live streams; made the demo finite
  and resumable; removed the tray popover attachment; raised high-contrast muted text.
- **Proof:** bundled Prism loads with `MORSE_PRISM_LIB` unset; the opt-in speech test and manual
  `morse speech` exercise output; store/server/prompt tests
  pass; `go test ./...` and `golangci-lint` are clean.

### Proved Prism backend selection and SAPI controls

- **Why:** NVDA hides rate, volume and voice controls, so those code paths were untested. The
  Phase 0 acceptance also requires voices, pause and resume.
- **What:** added `OpenBackend(path, name)` and `Backends()`, then exercised the SAPI backend.
- **Proof:** SAPI reports voices, rate 1.00, volume 0.50, speaking true, pause/resume/stop; NVDA
  still returns `NOT_IMPLEMENTED` instead of fake controls.

### Added an authenticated gotd callback and morse chats

- **Why:** `morse login` returned an API client after closing the connection, which made the
  client unusable for the next Phase 0 proof.
- **What:** `telegram.Run(ctx, cfg, fn)` keeps the client alive for the callback and hands over
  `*tg.Client`; `morse chats` calls `messages.getDialogs` and prints accessible titles and
  unread counts.
- **Proof:** `go test ./...` and lint pass; the command fails clearly without credentials. A
  live sign-in is still blocked on a test account.

### Chose gotd directly for encrypted sessions

- **Why:** gotgproto beta22 pins gotd v0.132.0, persists sessions and peers in its own plaintext
  SQLite database, and does not expose a `session.Storage` injection point. That conflicts with
  the encrypted-VFS requirement.
- **What:** implemented `internal/telegram` on gotd v0.179.0 with a `session.Storage` adapter over
  `internal/store`; added `morse login` and an interactive terminal prompter. Session blobs are
  stored in the encrypted archive, not a separate plaintext file.
- **Proof:** session-storage round-trip and plaintext-scan tests pass. A live Telegram sign-in is
  pending real API credentials; it is not claimed as tested yet.

### Integrated the Windows Wails v3 shell

- **Why:** the browser app mode is not a native desktop experience, and Wails' AssetServer cannot
  stream SSE.
- **What:** refactored the local server into a reusable component, added `morse wails`, and loaded
  the real `http://127.0.0.1:PORT` URL in a Wails v3 window with tray, global shortcut and
  single-instance handling.
- **Proof:** `CGO_ENABLED=0 go build ./cmd/morse` succeeds on Windows; a smoke run logs
  `MORSE Wails shell listening` and WebView2 initializes. The Linux cross-build uses the explicit
  non-Windows stub and succeeds.

### Proved htmx 4 SSE with an accessible live region

- **Why:** the chat view must receive messages without reloading and announce them without
  stealing focus.
- **What:** vendored htmx 4.0.2 and hx-sse, added `/demo/live` and `/demo/events`, and used a
  `role="log"` live region with `aria-live="polite"` and append-only swaps.
- **Proof:** `go test ./internal/ui -v` checks the rendered attributes, the
  `text/event-stream` content type and the first streamed message. A browser-level announcement
  and focus test is still pending; see PHASE0.md.

### Credited prior art and widened CI

- **Why:** respect the work MORSE learns from and keep every change verified with the best
  available tooling.
- **What:** added `NOTICE.md` with AyuGram Desktop and SleepyGram attribution; simplified the
  screen-reader claim; added gofumpt, golangci-lint, actionlint, a race job, dependency review,
  daily Dependabot and Dependabot auto-merge.
- **Proof:** `go vet ./...`, `go test ./...`, `golangci-lint run`, `actionlint` and
  `govulncheck ./...` pass locally.

## 2026-12-15 — Continuous conversations on Windows

- Replaced page navigation during normal use with anchored history and dialog continuation.
  Added encrypted private peer mappings, a shared desktop connection per account, account
  cleanup, local date headings and keyboard replies. See [the chat guide](PHASE3.md).
- A one-second Opus stream previously decoded to 47,688 usable samples after pre-skip.
  The encoder now drains its delay and trims padding to 48,000 samples.
- Windows checks passed for shuffled Go tests, vet, lint and a cgo-free executable. Separate
  race tests passed for UI, Telegram and storage with the documented modernc exception.
- Edge verified history from 123 synthetic messages, retry, drafts, replies, focus, duplicate
  updates and narrow layouts. With axe-core 4.14.1 the narrow conversation initially lacked
  an H1. A shared workspace heading fixed it. All four list and conversation states passed.
  Median Enter-to-focus latency over five local opens was 18.9 ms for 50 messages and 17.3 ms
  for one message. These timings exclude Telegram network latency.
- Run `python scripts/chat-smoke/smoke.py` and `python scripts/chat-smoke/accessibility.py` in a
  Python environment with Playwright and Edge. Set `AXE_CORE` to a local axe.min.js for the audit.
  NVDA, Narrator and live Telegram behavior remain unverified.

## 2026-12-21 — Message actions, search, drafts, voice notes and read-aloud

- Added the continuous-workspace companions: message actions (edit, forward, react, delete),
  in-chat search with paging and jump, encrypted per-account drafts and replies, pin/mute chat
  options, mark-as-read, bot command insertion, document upload with progress/cancel,
  downloads, voice note recording/upload and Ogg/Opus playback, and Prism read-aloud controls.
- Hardened the watcher and pool and reconnect gap recovery: recursive history walk on
  reconnect, duplicate suppression, audio URLs for live voice rows and local day headings.
  Voice note round-trip was verified in Edge with a fake microphone; all browser scenarios
  pass locally.
- Go updated to 1.27.5 with gotd v0.180.0 and golangci-lint v2.16.0; `main` CI had been red
  only because Go 1.27.4 contained standard-library vulnerabilities fixed in 1.27.5.
- Documentation updated across README, AGENTS, ARCHITECTURE, PHASE0–3, ACCESSIBILITY, BACKLOG
  and the home page.

## 2026-12-21 — Prism speech controls and capability gating

- Added `GET /chats/read-aloud` reporting backend capabilities and current pause, rate, volume
  and voice values, plus POST actions for pause, resume, rate, volume and voice.
- Added Engine capability helpers; the chat tools render only controls the active backend
  advertises, announce changes, and explain when a screen reader owns rate, volume and voice.
- Updated PRISM, ARCHITECTURE, ACCESSIBILITY, BACKLOG and unit tests.

## 2026-12-21 — Server-side sign-out, account labels and isolation tests

- Added `telegram.LogOut` (`auth.logOut`) and `chatService.SignOut`, plus a confirmed
  **Sign out on Telegram** form on the accounts page that revokes the Telegram session and then
  removes the local account. Handler tests cover success, confirmation, stale account,
  unavailable adapter and backend failure; Telegram tests cover the logout request.
- Accounts and chats pages now show the active account display name and ID in a status element.
- Added two-account handler isolation tests for dialogs, history, send targets and
  cross-account rejection. Updated README, ARCHITECTURE, PHASE2 and BACKLOG.

## 2026-12-22 — Per-account Ghost Mode for read receipts and silent sending

- Added encrypted per-account privacy settings (`privacy:<accountID>`) and a **Privacy and
  preservation** form on the accounts page.
- With Ghost Mode on, outbound messages and topic replies use Telegram's silent flag, and
  Mark as read is refused with an explanation instead of sending a read receipt. Online,
  typing and story-view updates are not sent by this build at all.
- Added store, Telegram request, handler, mark-read and chat-service tests; documented the
  subset and remaining privacy work in BACKLOG, ARCHITECTURE, README and PHASE5.
- Ghost Mode now also hides upload progress values in the workspace upload control while keeping
  the status and Cancel reachable.

## 2026-12-22 — Preserve deleted messages locally

- Added store migration 7 with encrypted `deleted_messages`; removing a cached message moves
  it to the deleted archive, and history merges preserved rows back into online pages and the
  offline fallback with a clear local marker.
- Deleted rows show the original text and hide reply, action, download and audio controls; the
  message-action dialog transforms a deleted row in place and keeps focus.
- Added store, service merge and handler tests; updated the Edge action scenario, BACKLOG,
  PHASE5, ARCHITECTURE, README and AGENTS.

## 2026-12-22 — Record and show message edit history

- Store migration 8 adds encrypted `message_edits`; refresh updates and local edits append
  the previous text when it changes, and `MessageEdits` returns revisions oldest first.
- `GET /chats/edits` serves revisions; the message-actions dialog shows them in an ordered
  list with accessible version labels and status, or explains there are none.
- Added store, handler and Edge fixture coverage; updated BACKLOG, PHASE5, ARCHITECTURE,
  README and AGENTS.

## 2026-12-22 — Microphone device selection for voice notes

- The voice-note controls now enumerate audio inputs, offer a labelled Microphone selector,
  remember the selected device and apply it as a getUserMedia deviceId constraint; unavailable
  saved devices produce an explicit announced error.
- Updated BACKLOG, ARCHITECTURE, PHASE3 and the Edge voice-note fixture to check the selector.

## 2026-12-22 — Per-account Prism auto-read with per-chat pause

- Added encrypted speech preferences (`speech:<accountID>`) with auto-read and muted peers,
  an accounts-page Speech and reading form, and Pause/Resume auto-read controls in Chat tools.
- Incoming live-stream text messages are read aloud through Prism when auto-read is on for
  the account and the chat is not paused; outgoing, deleted, blank or muted messages are
  skipped. Added store, handler and adapter tests; documented limits.
- The message-action browser scenario now runs axe-core audits on the edit dialog, edit history
  list and preserved deleted message; all passed with AXE_CORE set.

## 2026-12-22 — Read aloud from here in the message-actions dialog

- Added a Read aloud from here button that joins the selected message and following non-deleted
  loaded messages and sends them through the existing Prism read endpoint, announcing start in
  the chat status. Extended the fixture with a no-op reader and the Edge action scenario with
  axe-core audits; documented the phase limits.

## 2026-12-22 — Pinned CI actions and exact release tools

- Pinned every third-party GitHub Action in the workflows to a verified full commit SHA with a
  version comment, corrected dependency review to the existing v5.0.1 tag and pinned
  GoReleaser to v2.20.6.
- Added pinning policy to docs/CI.md, ARCHITECTURE, BACKLOG and AGENTS.

## 2026-12-22 — Forum topic browsing, paged topic history and topic sending

- Added an optional TopicService UI boundary and desktop adapter mapping; conversation
  headers link to a topic list, topic views page through TopicHistory, preserve the topic in
  reply/paging links and redirects, and send new top-level messages via SendTopic with replies
  via Reply. Topic views omit the peer-wide live stream until topic-filtered updates exist.
- Added handler tests for navigation, paging, sends/replies, validation, errors and
  unavailable services; updated BACKLOG, PHASE3, ARCHITECTURE, README and AGENTS.

## 2026-12-22 — Axe-core coverage across the remaining chat fixture states

- Draft, keyboard-shortcut, voice-note and playback browser fixtures now run axe-core audits
  when AXE_CORE is set; drafts (reply target), shortcuts dialog, voice preview/sent states and
  playback controls all passed in Edge. Updated ACCESSIBILITY and BACKLOG with exact coverage
  and remaining home/demo/search HTML checks.
