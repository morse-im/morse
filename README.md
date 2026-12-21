# MORSE

**Message-Oriented Relay & Speech Engine** — a screen-reader-first Telegram client.

[![CI](https://github.com/morse-im/morse/actions/workflows/ci.yml/badge.svg)](https://github.com/morse-im/morse/actions/workflows/ci.yml)
[![CodeQL](https://github.com/morse-im/morse/actions/workflows/codeql.yml/badge.svg)](https://github.com/morse-im/morse/actions/workflows/codeql.yml)

MORSE is a local-first desktop client for blind and low-vision people. It is not a minimal
demonstration: the goal is a complete Telegram client where every flow — signing in, switching
accounts, reading a forum, sending a voice note, restoring a deleted message, changing speech
settings — can be completed with a keyboard and a screen reader alone.

Accessibility is not a feature added at the end. It is the acceptance criterion for every change.

> **Status: pre-alpha.** Phase 0 is not signed off. A runnable local server, encrypted session
> store, Prism bridge, gotd login/chats/send/history commands, continuous chat workspace, Wails
> shell and htmx SSE demo exist. See [docs/PHASE0.md](docs/PHASE0.md) for proof and remaining
> blockers. [Phase 3](docs/PHASE3.md) covers in-chat search, message actions, encrypted local
> drafts, document upload/download and voice notes. Expand **Chat tools** in the conversation
> header to mark a chat as read, change pin or mute settings, use Prism, insert bot commands
> where available or record and send a voice note. On the Accounts page you can sign out on
> Telegram, enable a per-account Ghost Mode that refuses read receipts and sends silently, and
> opt into Prism auto-read of incoming live messages with a per-chat pause. Forum topics are
> browsable with paged topic history and topic sending. Browser fixtures pass locally; live
> Telegram verification and a manual NVDA/Narrator pass are still pending.

## What MORSE aims to be

MORSE is built around three ideas:

1. **A complete client, not a reduced one.** Private chats, groups, channels, forums and topics,
   media, files, voice messages, reactions, replies, forwards, edits, deletions, folders, search,
   drafts, profiles, bots, Mini Apps and Telegram Business features.
2. **A local client.** Messages, media and session keys stay on the user's machine. There is no
   MORSE server between the user and Telegram.
3. **A screen-reader client.** Ordinary semantic HTML, predictable focus, meaningful live-region
   announcements and a keyboard path for every action.

The 1.0 scope also includes the privacy and preservation features people expect from a modern
Telegram client:

- **Ghost Mode** - control read receipts, online status, typing indicators, upload progress,
  story views and "send without sound". Per-account read-receipt refusal, silent sending and
  hidden upload-progress values are implemented; online/typing/story updates are not sent by
  MORSE yet, and the remaining switches are planned.
- **Anti-recall** - keep locally deleted messages, deleted chats, disappearing media and bot
  messages. Deleted messages are preserved in the encrypted archive and shown with a local
  marker; the remaining retention features are planned.
- **Edit history** — preserve every version of an edited message. Earlier versions are recorded
  in the encrypted archive and listed in the message-actions dialog; retention policies are
  planned.
- **Local archive** — text and metadata kept indefinitely; media cached on demand.
- **Notification center** — native notifications, per-chat rules, Telegram sounds, grouping and
  optional Prism read-aloud.
- **Multiple accounts** — up to 12 accounts, all connected at the same time.

Calls, stories, payments, translation and proxies are deliberately later phases. Secret chats are
not supported because the chosen Telegram stack (gotd/td) does not implement them.

## Accessibility

- **Semantic HTML first.** Real landmarks, headings, lists, buttons, links and labels. No canvas
  controls, no clickable `div`s, no accessibility overlays.
- **Keyboard only.** Every action has a keyboard path, visible focus, no focus traps and
  predictable focus restoration after updates.
- **Announcements, not surprises.** New messages, errors and connection changes are exposed through
  live regions. Status is never communicated by color alone.
- **Speech through Prism.** MORSE does not ship a screen reader. It uses
  [Prism](https://github.com/ethindp/prism) to speak through the screen reader the user already
  runs, or a system TTS engine when none is active. Prism is the only speech backend; if it is
  unavailable, the chat reports a speech error and remains usable. The official
  Prism 0.18.4 DLLs are embedded in the Windows build and extracted to the user cache; set
  `MORSE_PRISM_LIB` only to override them during development. Use `morse speech` or focus a
  message in the browser or Wails and press Alt+R to read it aloud. Alt+Shift+R stops speech.
- **Readable at any size.** 200% zoom, high contrast, dark theme, Windows forced-colors mode and
  reduced motion.
- **Designed for screen readers.** NVDA and Narrator on Windows are the primary test
  targets. Manual testing is required for every release; current evidence is tracked in
  [docs/PHASE0.md](docs/PHASE0.md).

## How it works

MORSE is a single Go binary. It talks to Telegram directly over MTProto and serves its interface
on `127.0.0.1`. The UI is server-rendered HTML.

```text
morse.exe
├── Telegram client (gotd/td MTProto; gotgproto deferred)
├── local HTTP server on 127.0.0.1
├── server-rendered HTML (templ) + htmx + SSE
├── encrypted SQLite sessions, peer mappings, drafts and text archive
├── speech bridge (Prism through purego)
└── shells: browser app mode + Wails v3 native window
```

Two shells share one `http.Handler`:

- **browser app mode** — `morse serve` opens Edge/Chrome with `--app=http://127.0.0.1:PORT`;
- **Wails v3** — `morse wails` puts the same local server in a native Windows window, with tray,
  global shortcut and single-instance behavior. The Wails shell is Windows-only for now; other
  platforms use the browser shell. `morse wails -miniapp-url <url>` opens a separate Mini App
  window; it is a transport window only until Telegram `initData` handling lands.

The local server refuses non-loopback bind addresses and rejects non-loopback `Host` headers.
The UI uses a per-process session token, an HTTP-only session cookie and CSRF checks on
state-changing requests; keep the server on loopback.

Wails' built-in AssetServer is not used for the UI because it does not support streaming
responses; Wails loads the real local server instead, so SSE is available in both shells. The
native SSE proof is still manual and is tracked in [docs/PHASE0.md](docs/PHASE0.md). Use
`morse wails -demo` to open the live stream directly.

The desktop design avoids cgo:

- Prism is loaded dynamically through [purego](https://github.com/ebitengine/purego);
- SQLite uses a pure-Go driver with a page-level encryption VFS (Adiantum);
- the voice encoder uses pure-Go Opus and writes Ogg audio.

Mobile is planned later. Wails mobile is experimental and requires cgo, which is acceptable when
that phase starts.

## Platforms

| Platform | Status | Screen reader |
| --- | --- | --- |
| Windows 10/11 | Primary target | NVDA, Narrator |
| macOS | Later | VoiceOver |
| Linux | Later | Orca (Chromium shell fallback) |
| Android | Later | TalkBack |
| iOS | Later | VoiceOver |

The Windows build uses the Edge WebView2 runtime that ships with Windows.

## Sign in (early)

`morse login` stores the Telegram session in the encrypted archive. API credentials come from
your own application at <https://my.telegram.org/apps>; they are never committed.

```powershell
$env:MORSE_API_ID = "123456"
$env:MORSE_API_HASH = "your-api-hash"
# 64 hex characters (32 bytes). Development bridge until the OS keystore lands.
$env:MORSE_DB_KEY = "<64-hex-characters>"
# Or read the key from a file so it never enters shell history:
# $env:MORSE_DB_KEY_FILE = "C:\path\to\morse.key"
go run ./cmd/morse login
```

The login code and two-step password are read without terminal echo. If stdin is not a real
terminal, MORSE refuses to read a secret rather than echoing it. The command prompts for the
phone number, login code and two-step password when needed. The session is written to
`data/morse.db`; the archive is encrypted, but the session record does not
have an application-level MAC yet. Do not use a production account for early testing.

After signing in, list the first dialogs without opening the UI:

```powershell
go run ./cmd/morse chats --limit 50
# A second account uses its own encrypted session bucket:
go run ./cmd/morse login --account work
go run ./cmd/morse chats --account work --limit 50
# Send and read recent messages (peer: @username, me or a dialog peer ID):
go run ./cmd/morse send --peer @username --text-file message.txt
go run ./cmd/morse history --peer @username --limit 20
# List the local account registry (needs only the archive key):
go run ./cmd/morse accounts
# Read text aloud through Prism (Windows; uses the bundled DLLs):
go run ./cmd/morse speech "MORSE speech test"
```

Login, chats and the account registry are implemented; store behavior is unit-tested and CLI
command tests are tracked in [docs/BACKLOG.md](docs/BACKLOG.md). A live Telegram sign-in is still
pending real test credentials. See [docs/PHASE0.md](docs/PHASE0.md) for the exact exit criteria.

## Building

MORSE uses the latest stable Go release. Verified against <https://go.dev/dl/> on 2026-12-07:
**go1.27.5** is the newest stable release, and the module pins exactly that version in
`go.mod`. Check the download page before building; no C toolchain is needed.

```sh
go tool templ generate
go build -trimpath -o bin/morse ./cmd/morse
./bin/morse -open=false
```

On Windows use `-o bin/morse.exe` and run `.\bin\morse.exe`; an explicit output name
without `.exe` is kept literally. Open `http://127.0.0.1:<port>` printed by the server,
run without `-open=false` to open a browser window, or run `morse wails` for the native shell.

Run the checks locally with:

```sh
go vet ./...
go test ./...
go tool govulncheck ./...
```

Browser scenarios in `scripts/chat-smoke/` use Playwright with Edge or Chromium. Run
`python scripts/chat-smoke/smoke.py` for the workspace, gap recovery and search;
`accessibility.py`, `actions.py`, `drafts.py`, `shortcuts.py`, `playback.py`, `voice.py`
and `accounts.py` cover the additional flows. `voice.py` needs a Chromium channel with
fake media devices; set `AXE_CORE` to a local `axe.min.js` for the axe-core audit.

CI runs vet, tests and builds on Windows, Linux and macOS with `CGO_ENABLED=0` on pushes
to `main`, pull requests and a daily schedule; `govulncheck` runs on Linux. CodeQL runs on
pushes, pull requests and daily. Releases are built by GoReleaser for Windows amd64 and for
Linux/macOS amd64 and arm64; Windows arm64 is excluded until Prism ships arm64 DLLs. See
[docs/RELEASING.md](docs/RELEASING.md).

## Roadmap

The full plan lives in [docs/PLAN.md](docs/PLAN.md). The short version:

- **Phase 0** — feasibility spikes: Prism via purego, encrypted pure-Go SQLite, pure-Go Opus,
  Wails + localhost + SSE + NVDA, htmx SSE, gotd login/chats, Mini App window.
- **Phase 1** — repository foundation, local server, templ layout, accessible shell, CI.
- **Phase 2** — up to 12 accounts, encrypted sessions, account switching and server-side
  sign-out.
- **Phase 3** — chats, history, sending, receiving, forums, media, search, message actions.
  See [docs/PHASE3.md](docs/PHASE3.md) for the current workspace and remaining work.
- **Phase 4** — voice messages and Prism read-aloud.
- **Phase 5** — Ghost Mode, anti-recall, edit history, local archive.
- **Phase 6** — notifications, bots, Mini Apps, Business features.
- **Phase 7** — 1.0 hardening, accessibility audit, signed updates, portable release.
- **Phase 8** - macOS and Linux (deferred until after Phase 7).
- **Phase 9** - Android and iOS (deferred; not part of the current scope).

**1.0 is done** when a blind user running NVDA or Narrator can complete the full scenario above
without touching a mouse.

## Repository layout

```text
cmd/morse/          entry point, account commands and Wails shell
internal/
  logging/          zerolog and rotating file writer
  speech/           Prism through purego, feature gating, voices
  store/            encrypted SQLite, migrations, session storage
  telegram/         gotd/td auth, session adapter, dialogs, updates, messaging, search, actions, media, sanitization
  ui/               HTTP handlers, templ views, SSE demo
  voice/            pure-Go Opus and Ogg container
web/
  templates/        templ components
  static/           vendored CSS and JavaScript
docs/               status, architecture, accessibility, CI and decisions
```

## Documentation

- [Phase 0 readiness](docs/PHASE0.md) - what is proven, what is blocked
- [Phase 1 readiness](docs/PHASE1.md) - repository foundation evidence
- [Phase 2 status](docs/PHASE2.md) - account switcher, session token, local removal and Telegram sign-out
- [Phase 3 status](docs/PHASE3.md) - workspace controls, history, search, actions, media and offline reads
- [Phase 5 status](docs/PHASE5.md) - Ghost Mode read receipts and silent sending; anti-recall planned
- [Remaining work](docs/BACKLOG.md) - every open item through Phase 9
- [Review loop](docs/REVIEWS.md) - four independent whole-repository audits and the stop rule
- [Bundled Prism](docs/PRISM.md) - version, hashes, extraction and update procedure
- [Manual test runbook](docs/MANUAL-TESTS.md) - NVDA, Narrator, Prism, Wails and Telegram checks
- [CI](docs/CI.md) - path filters, required gate and local checks
- [Plan](docs/PLAN.md) - scope, phases, risks and open questions
- [Development log](docs/DEVLOG.md) — what changed and how it was verified
- [Architecture](docs/ARCHITECTURE.md) — the decisions behind the client
- [Accessibility](docs/ACCESSIBILITY.md) — the contract every feature must meet
- [Contributing](CONTRIBUTING.md)
- [Code of conduct](CODE_OF_CONDUCT.md)
- [Notices and attribution](NOTICE.md)
- [Releasing](docs/RELEASING.md)
- [Security policy](SECURITY.md)

## Contributing

Contributions are welcome, especially from blind and low-vision users and from people who test
with screen readers. Please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull
request.

## Attribution

MORSE's feature research builds on [Telegram Desktop](https://github.com/telegramdesktop/tdesktop),
[AyuGram Desktop](https://github.com/AyuGram/AyuGramDesktop) and
[SleepyGram](https://github.com/slpkbt/SleepyGram). Ghost Mode, anti-recall, edit history and the
local archive are ideas studied in those projects. See [NOTICE.md](NOTICE.md) for the full
attribution and dependency licenses.

## License

MORSE is licensed under the [GNU General Public License v3.0](LICENSE).

MORSE is an independent project. It is not affiliated with, endorsed by, or sponsored by
Telegram Messenger Inc. "Telegram" is used only to describe the service this client connects to.
