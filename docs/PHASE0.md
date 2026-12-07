# Phase 0 readiness

Last checked: 2026-12-07. Phase 1 starts only when every row is **DONE** or explicitly waived in
writing. A green unit test is not a substitute for the manual screen-reader check.

| Item | Status | Evidence | Remaining |
| --- | --- | --- | --- |
| Prism through purego | DONE | NVDA and SAPI smoke tests; feature mask, output path, voices | None |
| Encrypted SQLite | PARTIAL | DB and open-WAL plaintext scans, wrong-key rejection, restart | No local test for a SQLite temporary file; the VFS documents temp encryption |
| Pure-Go Opus | PARTIAL | Encoder/decoder round-trip, Ogg/Opus container | WAV capture, playback and CPU measurement |
| Wails window + SSE | PARTIAL | Shell smoke test; `morse wails -demo`; local SSE page tests | Wails window with live SSE under NVDA/Narrator |
| htmx 4 live region | PARTIAL | Markup/SSE tests; Chromium appended messages 1–14 while focus stayed on a link | NVDA/Narrator announcement check |
| gotd login + chats | PARTIAL | Encrypted session login, `morse chats`, unit tests | Live sign-in with real credentials; send/receive; fetch proof |
| Mini App window | BLOCKED | Wails v3 public API has no transparent/webview bridge option | Decide separate window versus external browser; implement later |

## Evidence

### Prism

```powershell
$env:MORSE_PRISM_LIB = "D:/Temp/opencode/prism-extract/dynamic/release/bin/prism.dll"
go test ./internal/speech -run TestPrism -v
```

Observed: Prism 0.18.4, NVDA backend `features=0x1000000000000b5`; SAPI backend lists
voices, sets rate and volume, reports speaking, pauses, resumes and stops. NVDA correctly
returns `NOT_IMPLEMENTED` for controls it does not expose.

### Encrypted store

`go test ./internal/store -v` proves encrypted DB bytes, requires an open WAL and scans it for
plaintext, then proves restart, session storage and wrong-key rejection. The VFS README states
that the database, journal, WAL and temporary files are encrypted; a local forced-temp-file test
is still needed before claiming that row DONE.

### Voice

`go test ./internal/voice -v` round-trips Opus frames and an Ogg/Opus stream. Capture, playback
and CPU numbers are not measured yet.

### htmx in Chromium

Opened `/demo/live` in the real browser. The stream appended messages 1 through 14, kept
`role="log"`, `aria-live="polite"` and `hx-ext="sse"`, and left focus on the "Back to the
home page" link while new messages arrived. This proves the htmx transport and focus contract;
the screen-reader announcement itself still needs NVDA/Narrator.

### Wails

`bin/morse.exe wails` starts the Wails v3.1.0 shell, loads the local HTTP server and logs
WebView2 initialization. `bin/morse.exe wails -demo` loads `/demo/live` directly.
`go test ./internal/ui` covers the live markup and SSE stream. The screen-reader behavior in the
native window is still a manual test.

### Telegram

`go test ./internal/telegram` covers the encrypted `session.Storage` adapter.
`telegram.Run` keeps the client alive for its callback, and `morse chats` fetches dialogs
through `messages.getDialogs`. `morse login` and `morse chats` fail with a clear message
when credentials are absent. No live sign-in has been performed because no test account
credentials were supplied.

## Exit blockers

1. **Live Telegram proof.** A dedicated test account and its own API ID/hash are needed for
   login, chat list, send and receive. Never use a primary account.
2. **Mini App scope.** Wails v3 does not expose the transparent webview needed for Telegram Mini
   Apps. Either accept an external browser or design a separate bridge window.
3. **Manual screen-reader pass.** NVDA and Narrator must confirm the htmx live region, focus
   return, Wails focus after Alt+Tab, and Prism output. The exact steps are in
   [MANUAL-TESTS.md](MANUAL-TESTS.md).
4. **Remaining proof.** Direct temp-file encryption test, WAV/playback/CPU measurement.

Phase 1 was not started while these items are open. The code and tests for the completed parts
are on `main`.
