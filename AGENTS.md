# AGENTS.md

MORSE is a screen-reader-first, local-first Telegram desktop client. This file is the source of
truth for working in this repository. Update it whenever commands, architecture, CI or hard
constraints change.

## Status

- Pre-alpha. Prism, encrypted SQLite and Opus/Ogg spikes pass; Wails, gotd login/chats,
  live updates, continuous chat workspace, message actions, search, drafts, uploads,
  downloads, voice notes, forum topics and Prism read-aloud exist. Phase 0 is not signed off.
  The exact blockers are in `docs/PHASE0.md`.
- Per-account Ghost Mode covers read-receipt refusal, silent sends and hidden upload progress.
  Per-account speech settings cover Prism auto-read in open live streams with per-chat pause.
  Deleted messages are preserved locally under anti-recall, and earlier text versions are
  recorded and listed as edit history. Notifications, bot keyboards/Mini Apps, Business
  features, the rest of Ghost Mode, deleted-chat/media anti-recall, retention policies,
  packaging and mobile are not implemented yet.
- Read `README.md`, `docs/PHASE0.md`, `docs/PLAN.md`, `docs/BACKLOG.md`, `docs/ARCHITECTURE.md`,
  `docs/ACCESSIBILITY.md`, `docs/CI.md`, `docs/MANUAL-TESTS.md`, `docs/PRISM.md`,
  `docs/DEVLOG.md` and `NOTICE.md` before large changes.
- The single remaining-work checklist is `docs/BACKLOG.md`; update it when an item is completed
  or explicitly waived.
- Do not claim an unimplemented feature works.

## Hard constraints

- **No cgo on desktop.** Run Go commands with `CGO_ENABLED=0`. Do not add dependencies that need
  cgo.
- **Prism is the only speech backend.** There is no Web Speech or browser-TTS fallback. The
  official Windows x64 Prism 0.18.4 DLLs are embedded in the binary and extracted to a versioned
  user-cache directory. `MORSE_PRISM_LIB` overrides the bundle for development.
- **SQLite is pure Go and encrypted** with `gosqlite.org/vfs/crypto` (Adiantum by default). The
  key is 32 bytes for Adiantum; AES-XTS (64 bytes) is available in the store API but the CLI
  accepts Adiantum keys only.
- **Voice is 48 kHz mono Opus.** `voice.OggWriter.WritePCM` requires `eos=true` on the final
  frame.
- **The local server refuses non-loopback binds** and validates the request `Host`. A
  per-session token and CSRF checks protect the UI. The Wails shell must load
  that server, not Wails' AssetServer, because the AssetServer does not support streaming/SSE.
- **Docs are English.** The UI will be English and Russian.
- **License is GPL-3.0.** Preserve attribution to Telegram Desktop, AyuGram Desktop and
  SleepyGram in `NOTICE.md`. Never remove source links.
- **templ generated files are committed.** Edit `.templ`, run the generator and commit the
  generated `_templ.go`; never hand-edit generated files.
- **Keep the UI Telegram-like.** Follow Telegram Desktop and SleepyGram interaction patterns.
  When an interface or label differs for accessibility, document the reason in the docs.

## Commands

```sh
# Generate committed templ code after editing .templ files
go tool templ generate

# Verification
go vet ./...
go test -count=1 -shuffle=on ./...
go build -trimpath ./...

# Formatting: gofumpt, excluding generated templ files
# CI runs the equivalent of:
git ls-files '*.go' | grep -v '_templ.go' | xargs go tool gofumpt -l

# Linting and security (Go 1.27.5, golangci-lint v2.16.0 and Node/npx are required)
golangci-lint run --timeout=5m
go tool actionlint
go tool govulncheck ./...

# Run the local server without opening a browser
go run ./cmd/morse -open=false -log-dir=logs -log-level=debug

# Run the native Windows shell (CGO_ENABLED=0)
go run ./cmd/morse wails -log-dir=logs -log-level=debug

# Build the binary
go build -trimpath -o bin/morse.exe ./cmd/morse

# One package or one test
go test ./internal/store -v
go test ./internal/voice -run TestOggOpusRoundTrip -v
go test ./internal/ui -run TestHome -v
```

Sign in on Windows PowerShell (prompts for phone/code/2FA; use your own my.telegram.org app):

```powershell
$env:MORSE_API_ID = "123456"
$env:MORSE_API_HASH = "..."
$env:MORSE_DB_KEY = "64-hex-characters"
go run ./cmd/morse login
```

Prism smoke test on Windows (this actually speaks through the active screen reader or TTS):

```powershell
$env:MORSE_PRISM_LIB='D:/path/to/prism.dll'
go test ./internal/speech -run TestPrismSpeaks -v
```

The official Prism DLLs and their dependencies are committed under `internal/speech/binaries/`
and embedded into the binary. They are extracted to a versioned user cache at runtime; set
`MORSE_PRISM_LIB` only to override the bundle during development.

## Layout

- `cmd/morse/main.go` — CLI entrypoint; `serve`, `wails`, `login`, `chats`, `send`,
  `history`, `accounts`, `speech`, `version` and `help`; flags `-addr`, `-open`, `-log-dir`,
  `-log-level`, `-demo`, `-miniapp-url` and `-shortcut`.
- `cmd/morse/chat_service.go` — desktop `ChatService` adapter over the encrypted archive,
  shared connection pool, updates, search, actions, dialog options, bot commands and media.
- `cmd/morse/wails_windows.go` — Windows Wails v3 shell; loads the local server URL, adds tray and
  a global shortcut. `cmd/morse/wails_other.go` returns a clear error on other platforms.
- `cmd/morse/login.go` — `morse login`, reads API credentials and the archive key from the
  environment and stores the Telegram session in the encrypted archive.
- `cmd/morse/speech.go` — `morse speech`, links Prism into the production binary and reads text
  aloud with the selected backend.
- `internal/telegram` — gotd client, interactive Prompter, `session.Storage`, dialogs,
  history/send, updates (`watch.go`), search, message actions, dialog options, bot commands,
  media and terminal sanitization. `pool.go` shares a desktop connection per account.
  gotgproto is deliberately not used; see ARCHITECTURE.
- `internal/ui/server.go` — `New() http.Handler`, routes, session/CSRF checks, CSP and
  security headers.
- `web/templates/*.templ` — semantic layout and home page; generated `_templ.go` files are
  committed.
- Both shells start at `/chats`. `web/static/chats.js` enhances templ fragments with anchored
  history, keyboard navigation and EventSource; companion scripts add search, actions, drafts,
  read-aloud, playback, downloads, mark-read, pin/mute, bot commands, voice notes and uploads.
  Browser scenarios live in `scripts/chat-smoke/`; run `smoke.py` and `accessibility.py` with
  Python Playwright and Edge or Chromium against the local fixture.
- `web/static/` — embedded CSS and scripts; update `embed.go` when adding a new extension.
- `internal/store/` — encrypted SQLite; migrations, sessions, accounts, archived chats and
  messages, drafts and peer mappings.
- `internal/speech/` — Prism purego bindings and platform library loaders.
- `internal/voice/` — Opus codec, Ogg/Opus writer and voice note encoder.
- `internal/logging/` — zerolog JSON logs with lumberjack rotation; use `logging.Redact` for
  values that might contain message text or secrets.
- `.github/workflows/` — CI, CodeQL, dependency review, Dependabot auto-merge and Release.
- `.goreleaser.yaml` — Windows amd64 plus Linux/macOS amd64 and arm64. Windows arm64 is
  excluded because the bundled Prism DLLs are x64.
- `docs/` — plan, architecture, accessibility contract, development log and releasing guide.

## CI/CD

- CI runs on Windows, Linux and macOS with `CGO_ENABLED=0`; it also runs a Linux race job, lint,
  workflow lint, coverage upload and `govulncheck`.
- golangci-lint uses `default: all` with a short, reasoned disable list in `.golangci.yml`.
  Do not add a blanket disable; fix the finding or document why the linter conflicts.
- The race job excludes `internal/voice` and `internal/store` from the main run. Every
  application package that imports SQLite also needs
  `-gcflags='modernc.org/...=-d=checkptr=0'`; Opus uses the equivalent
  `github.com/kazzmir/opus-go/...` flag. Both codecs are transpiled C and are not checkptr-clean.
  The race detector stays enabled on MORSE code.
- CI uses one concurrency group per ref and `cancel-in-progress: false`. The running run is
  never cancelled; GitHub keeps at most one pending run per group and may replace it when a newer
  run is queued. Do not treat the queue as durable.
- CI and CodeQL run daily. Schedule/manual CI runs the complete suite. Dependency review runs only
  for `go.mod`, `go.sum` or Dependabot config changes. Branch protection must require **only**
  the `CI gate` job, never the individual matrix legs, CodeQL or dependency review.
- Dependabot checks daily for Go modules and GitHub Actions. The auto-merge workflow enables
  squash auto-merge for patch and minor Dependabot PRs; major updates require review. Branch
  protection requires the CI checks.
- Releases are created by pushing a tag such as `v0.1.0`; GoReleaser publishes five archives,
  `checksums.txt`, a source archive and release notes. Builds use `-trimpath` and
  `-buildvcs=false`. See `docs/RELEASING.md`.
- Latest stable Go release; `go.mod` currently pins Go 1.27.5. CI uses `check-latest`.
  `go.mod` uses `tool` directives for templ, actionlint, govulncheck and gofumpt; keep them.

## Gotchas

- `.gitignore` must keep binary rules anchored (`/morse`, `/morse.exe`). A bare `morse` rule once
  hid the entire `cmd/morse` source directory.
- `go mod tidy` must leave `go.mod` and `go.sum` unchanged; CI checks the diff.
- `internal/store` APIs take `context.Context`; use `ExecContext`, `QueryRowContext` and
  `BeginTx`.
- `internal/speech` exposes `Voices()` only for backends that advertise the feature. It
  copies C strings with `**byte` and `unsafe.Slice`; never convert `uintptr` to
  `unsafe.Pointer`. The SAPI test proves enumeration; NVDA returns `ErrNotImplemented`.
- `internal/voice` is fixed to 48 kHz mono and 960-sample frames. Do not silently accept other
  frame sizes.
- `TestPrismBundled` runs by default with the embedded DLLs; it skips only when the host exposes
  no speech backend. `TestPrismSpeaks` additionally requires `MORSE_PRISM_LIB` and speaks through
  the chosen backend.
- Never reuse Telegram Desktop's official `api_id`/`api_hash`; users supply their own from
  `my.telegram.org`.
- No telemetry. Logs are JSON through zerolog and rotate through lumberjack; they must not
  contain message text, session material or encryption keys. Use `logging.Redact` for values that
  might contain them.
- Tests use `t.TempDir()` and `httptest`; do not add network or external service dependencies.
- The app is pre-alpha; keep the README status honest.

## Commits and attribution

- Commit format: `type(scope): summary`, then a body with `Why:`, `What:` and `Proof:`.
- Commit often in small, verifiable units and push to `main`.
- When adapting code or ideas from another project, keep its copyright header, add the source
  link and update `NOTICE.md`.
- Update this file when commands, structure, CI or constraints change.

## Working with the user

- The user writes in Russian; repository docs and code comments are English.
- The user wants the latest/best tooling, maximum CI coverage, daily dependency checks and
  auto-merge. Prefer current stable releases and verify them rather than guessing. Third-party
  GitHub Actions stay pinned to full commit SHAs with version comments (Dependabot updates
  them); release and lint tool versions are exact.
- Use the browser or web search when current external information is needed; Google is the
  preferred search engine.
- Keep progress moving autonomously and report what changed, why, and how it was verified.
