# Architecture

This document records the decisions that shape MORSE and the reasons behind them. It is expected
to change as implementation teaches us something new, but changes should be deliberate.

## Goals

1. A blind or low-vision person can complete every core task with a keyboard and a screen reader.
2. The client is local-first: messages, media and credentials stay on the user's machine.
3. Desktop builds avoid cgo and keep the runtime surface small.
4. The UI remains ordinary, semantic HTML — inspectable, scriptable and understandable.
5. The client is complete: messaging, privacy, preservation, notifications, bots and business
   features, not a reduced demonstration.

## Non-goals

- A pixel-perfect visual clone of Telegram Desktop.
- A single-page application, Electron, or a JavaScript build pipeline.
- Shipping `api_id` / `api_hash` or proxying traffic through a project-operated server.
- Custom-drawn controls, canvas-based UI, or accessibility overlays.
- Secret chats. The selected Telegram stack does not implement them.
- Claiming to be an official Telegram client.

## Prior art

MORSE's feature research builds on [Telegram Desktop](https://github.com/telegramdesktop/tdesktop),
[AyuGram Desktop](https://github.com/AyuGram/AyuGramDesktop) and
[SleepyGram](https://github.com/slpkbt/SleepyGram). Ghost Mode, anti-recall, edit history and the
local archive are ideas studied in those projects; AyuGram Desktop is the source project and
SleepyGram is its continuation. MORSE is an independent Go implementation and does not claim
authorship of those ideas. See [NOTICE.md](../NOTICE.md) for details.

## Process model

MORSE is a single Go executable. It starts a local HTTP server bound to `127.0.0.1` on a random
free port and opens the UI in an application window. The server is an implementation detail of
the desktop app, not a publicly reachable service.

The process owns:

- the Telegram connections and their encrypted sessions;
- the local archive, message cache and media cache;
- the rendered HTML interface;
- the speech bridge.

No project-operated backend exists. If the local process is off, nothing is listening.

## Rendering

The interface is server-rendered HTML.

- **templ** generates typed Go functions that produce HTML. Templates are compiled, so markup
  errors fail the build instead of appearing at runtime.
- **htmx** powers the demo. The chat workspace uses fetch for templ fragments and form submissions.
- **Conversation controls** use JavaScript to enhance each conversation. The header contains
  **Search chat** and a **Chat tools** disclosure for marking the chat as read, pin and mute
  options, Prism, bot commands where available and document upload. Message rows open an
  action dialog for edits, forwards, reactions and deletion.
- **Forum topics** appear through a **Forum topics** link when the chat service implements
  `TopicService`. Browsing lists topics with unread, pinned and closed labels and links to
  `topic=<id>`; a topic view pages through `TopicHistory`, keeps the topic in reply and paging
  links, and sends new top-level messages with `SendTopic` (replies use `Reply`). The
  peer-wide live stream is omitted in topic views until topic filtering exists.
- **Search** uses Telegram for the selected account and peer. The browser pages through results
  and uses message IDs to locate matches in history. The chat title filter runs locally.
- **SSE** streams new messages and status changes from the local server to the page.
- **Media** uses authenticated local endpoints for document upload/download, voice note
  recording/upload and Ogg playback. The browser previews recordings and reports microphone
  permission or device errors; no media is fetched automatically on page load.
- **Progressive enhancement**: forms submit and pages navigate without JavaScript. The enhanced workspace keeps the list, history, draft and focus in one window.

JavaScript is permitted for focus management, keyboard shortcuts, audio controls and small
enhancements. Every script must preserve semantics, focus and announcements.

We deliberately avoid React, Svelte, Vue, WASM in the UI and client-side routing. A chat client's
state is already authoritative on the server; duplicating it in the browser adds cost and
accessibility risk without adding capability.

## Shells

MORSE ships two shells that share one `http.Handler`.

### Browser app mode

`morse serve` launches Edge or another Chromium browser with
`--app=http://127.0.0.1:PORT`. This provides a window without browser chrome, the
WebView2/Chromium accessibility tree, and the screen reader settings the user already configured
for their browser.

### Wails v3

`morse wails` starts the same local server and opens a Wails v3 window at the local URL. Wails
provides native integration: tray icon, global hotkeys, native dialogs, notifications, single
instance, file associations and an installer.

Wails' AssetServer is deliberately not used for the UI. Its feature matrix does not support
response-body streaming, which would break SSE. Loading the real local server keeps streaming,
cookies, CSP, DevTools and browser fallback behavior intact. The core must not import Wails APIs;
Wails is a shell, not a foundation.

The Windows shell is implemented in `cmd/morse/wails_windows.go` and is selected with
`morse wails`. It loads the same local URL, so SSE and the browser accessibility tree are
preserved. Other platforms currently provide the browser shell; their Wails adapters are later
phases.

### Rejected alternatives

- **Electron** — large runtime, Node dependency, no accessibility advantage over the system webview.
- **Tauri** — same webview model but requires Rust for shell code.
- **Fyne / Gio / custom renderers** — poor or absent screen reader support.
- **Qt / MIQT** — cgo, a large toolchain and licensing complexity; possible fallback only.

## No cgo on desktop

Desktop builds are designed to avoid cgo:

- **Prism** is a C library loaded at runtime through
  [purego](https://github.com/ebitengine/purego). The official Windows x64 DLLs are embedded in
  the build and extracted to the user cache; no C toolchain is needed to build MORSE.
- **SQLite** uses a pure-Go driver. Encryption at rest is provided by a page-level encryption VFS
  (`gosqlite.org/vfs/crypto`, Adiantum by default) for the database and WAL. SQLite temporary
  storage is forced to memory, so it does not create plaintext temp files.
- **Opus** encoding and decoding use pure-Go codecs.
- **OS keystore** access is planned; the current development path reads `MORSE_DB_KEY` from the
  environment.

Mobile is out of scope for the desktop builds. Wails mobile is experimental and requires cgo; that
is accepted when the mobile phase starts.

## Telegram

- **gotd/td** is the MTProto engine. MORSE uses it directly, including authentication and
  session storage, so the session blob lives in the encrypted archive.
- **gotgproto was evaluated and deferred.** Its beta22 release pins gotd v0.132.0 and persists
  sessions and peers in a plaintext SQLite database. It does not expose an injectable
  `session.Storage`, so using it now would bypass the encrypted-VFS design. Revisit it when it
  supports custom storage, or keep the small set of helpers we need in this repository.

Users provide their own `api_id` and `api_hash` from `my.telegram.org`. They are never
committed, never logged and never bundled in releases. Official Telegram Desktop credentials must
not be reused in a third-party client.

The login flow supports phone number, login code and 2FA password entirely from the keyboard. QR
login, if added, is an additional option and never the only path.

**Current:** one encrypted `data/morse.db` holds `settings`, `sessions`, `accounts`,
`archived_chats`, `archived_messages`, `drafts`, `deleted_messages` and `message_edits` tables. `accounts` stores the local registry
(user ID, display name, username, timestamps); sessions are keyed by validated account IDs.
The desktop service opens one shared archive. A lazy pool keeps one gotd connection per active
account. Each subscriber receives a bounded queue. Overflow disconnects the slow subscriber so
it can refresh recent history. Closing the service stops connections and waits for work before
closing SQLite. Account removal also stops the associated connection and deletes the account's
session, metadata, peer mappings, archived dialogs/messages and drafts in one transaction.
Signing out on Telegram first calls `auth.logOut` to revoke the current server-side session,
then performs that same local cleanup; a failed remote logout leaves the local account intact
so it can be retried.

Private peer metadata is scoped to each account in encrypted settings. Per-account Ghost Mode
preferences live under `privacy:<accountID>` in the same encrypted settings table; the accounts
page edits them through `POST /accounts/privacy`. The editor loads and saves draft text and the
reply message ID through `/chats/draft`, keyed by account and peer. Separate databases and
media directories remain planned.

```text
accounts/<account_id>/       planned
  morse.db                   one encrypted archive per account
  media/                     encrypted media on demand
```

**Planned schema:** peers, users, chats, forums, topics, messages, versions, deleted messages,
media metadata, notifications, folders, scheduled messages, business settings and
read/ghost state. The `accounts` registry already exists; per-account archives and media
directories do not.

Archived dialogs and text messages, drafts and peer mappings are stored today. Removing a
cached message copies it to `deleted_messages` before active history forgets it; history reads
merge those preserved copies back as read-only rows marked "Deleted message preserved
locally". When a cached message changes text through refresh or a local edit, the previous text
is recorded in `message_edits` and served by `/chats/edits` to the message-actions dialog.
Per-account Ghost Mode refuses read receipts, sets Telegram's silent flag for sent messages
and topic replies, and hides upload progress values in the upload control; MORSE does not
send online, typing or story-view updates. Retention controls, media auto-download,
deleted-chat/media/bot-message anti-recall and archive retention policies remain product
requirements still to implement.

The encryption VFS provides confidentiality at rest, not authenticated encryption. Integrity
relies on SQLite and the operating system's disk integrity. Before 1.0, credentials and session
records must get an additional application-level MAC; that protection is not implemented yet.

## Speech

[Prism](https://github.com/ethindp/prism) is the only speech backend. It is a platform-agnostic
reader interface that routes speech to the screen reader already running on the system, or to a
TTS engine when no screen reader is active. It is licensed under MPL-2.0, compatible with this
project's GPL-3.0 license.

Prism is loaded through purego. The official Windows x64 dynamic release is embedded in the
binary and extracted to a versioned cache directory; `MORSE_PRISM_LIB` overrides it. There is no
Web Speech fallback. If Prism cannot speak, the chat displays an error and remains usable.

Both shells post read and stop requests to `/chats/read-aloud`. The browser sends the text of
the last focused message on request. The server opens one Prism engine lazily and serializes
read, stop and shutdown calls. Each read requests interruption. The CLI also exposes `morse speech`.

The target contract keeps read-aloud supplementary to the screen reader. On screen-reader
backends, speech rate, volume, voice, interruption behavior, queueing and per-chat rules belong
to the screen reader. MORSE reads the backend feature mask and hides or disables controls that
the backend does not implement. Screen-reader announcements use `prism_backend_output` (speech
plus braille); standalone TTS backends use `prism_backend_speak`.

The chat controls cover manual reading, stopping, and backend-advertised pause/resume, rate,
volume and voice settings (`GET /chats/read-aloud` reports capabilities; unsupported controls
are hidden). Per-account auto-read preferences live under `speech:<accountID>` in encrypted
settings and include muted peers; new incoming text in an open live stream is spoken through
Prism unless the account disabled auto-read or the chat is paused. The message-actions dialog
also sends the selected and following non-deleted loaded messages to Prism through **Read aloud
from here**. Speech queue management, always-on background auto-read and richer keyword rules
remain planned. Voice notes
are recorded through the browser microphone, encoded to Ogg/Opus by the local server and played
back through authenticated download URLs. The voice-note controls list audio input devices with
a labelled selector, remember the chosen device in browser storage, apply it as a getUserMedia
device constraint and explain when a saved device is unavailable.

## Accessibility architecture

The workspace separates the keyboard-readable history from the announcement log.

- Landmarks and a correct heading outline on every page.
- A skip link to the main content.
- Focus moves only when the user's context changes, and returns to the input after sending.
- A separate `role="log"` announces the chat title, available author, time and incoming text. Rendered history includes group authors; author names on live updates remain open.
- Errors use an assertive live region; connection status uses a polite one.
- No information is carried by color, icon or position alone.
- Dialogs use native `<dialog>` or a documented focus trap with Escape handling.
- The history region is one Tab stop. Arrow keys move between messages and Home loads older rows.

See [ACCESSIBILITY.md](ACCESSIBILITY.md) for the full contract and test plan.

## Logging

Logs are structured JSON written through zerolog to a lumberjack-rotated file. Rotation is
configurable in the logging package by size, backup count, age and compression; the command
currently exposes only `-log-dir` and `-log-level`. Message text, session material and
encryption keys must never be logged. `logging.Redact` is caller-applied, not an automatic hook.
Logs are local and are never uploaded.

## Security and privacy

- The local server refuses non-loopback bind addresses, checks the request `Host` against
  loopback names, uses a random port and sends a restrictive CSP plus standard browser hardening
  headers and HTTP timeouts. The local UI uses a per-process session token and CSRF checks.
- API credentials are supplied through environment variables and are never stored. The Telegram
  session is stored in the encrypted archive.
- Message content is never logged by default; callers must apply `logging.Redact`.
- Go modules are pinned and reviewed. Third-party GitHub Actions are pinned to full commit SHAs
  with version comments and maintained by Dependabot; GoReleaser runs the exact v2.20.6 tool
  release and golangci-lint the exact v2.16.0 release. Signed updates and reproducibility
  checks remain planned.
- There is no telemetry. Crash reports, if added later, are opt-in.
- Updates are not implemented; signing and verification are planned.
- Security reports go through GitHub private advisories, as described in
  [SECURITY.md](../SECURITY.md).

## Version policy

This document intentionally does not pin versions of Go, templ, htmx, gotd/td, Prism or Wails.
Versions change quickly. At implementation time, check the current stable release, its supported
Go version and its migration notes instead of copying versions from documentation or memory.

## Open questions

- Mini Apps: a separate Wails window now exists behind `-miniapp-url`, but Telegram
  `initData` validation and the transparent-webview bridge are not implemented. Accessibility
  inside third-party Web Apps remains unknown.
- Telegram Business API coverage: which methods are available through MTProto.
- Notification sounds: which Telegram APIs expose custom sounds and how to cache them.
- FTS5 support in the selected pure-Go SQLite driver.
- Bundling Prism shared libraries for macOS and Linux read-aloud.
- Wails no-cgo audit for each native feature on each platform.
- Whether a CLI mode (`morse read`, `morse speak`) belongs in the first release.
