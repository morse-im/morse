# Phase 0 readiness

Last checked: 2026-12-21. Phase 1 normally starts only when every row is **DONE** or explicitly
waived in writing. On 2026-12-07 the user explicitly waived that gate so work could continue;
this page still records the blockers and does not call Phase 0 complete. A green unit test is not
a substitute for the manual screen-reader check.

| Item | Status | Evidence | Remaining |
| --- | --- | --- | --- |
| Prism through purego | DONE | Bundled 0.18.4 loads; speech and NVDA/SAPI controls verified manually; `morse speech` and the chat read-aloud endpoint link the package into the production binary | Manual NVDA/Narrator pass remains |
| Encrypted SQLite | DONE | DB and open-WAL plaintext scans, wrong-key rejection, restart, `temp_store=MEMORY` | VFS temp-file bytes are not directly tested; tracked in BACKLOG |
| Pure-Go Opus codec/Ogg | PARTIAL | Encoder/decoder round-trip, Ogg/Opus container, local voice note capture/playback | CPU measurement on low-end hardware is Phase 4 work |
| Wails window + SSE | PARTIAL | Shell smoke test; `morse wails -demo`; local SSE page tests | Wails window with live SSE under NVDA/Narrator |
| htmx 4 live region | PARTIAL | Finite SSE with ids; Chromium appended 3 messages and kept focus on a link | NVDA/Narrator announcement check |
| gotd login + chats | PARTIAL | Encrypted session login, `morse chats`, send/history, `WatchPeer` updates and pool tests | Live sign-in with real credentials; live send/receive proof |
| Mini App window | PARTIAL | `morse wails -miniapp-url` opens a separate Wails window | Telegram `initData`, transparent/webview bridge, accessibility limits |

## Evidence

### Prism

```powershell
go test ./internal/speech -run TestPrismBundled -v
$env:MORSE_PRISM_SPEAK = "1"
go test ./internal/speech -run TestPrismBundledSpeaks -v
Remove-Item Env:MORSE_PRISM_SPEAK
```

Observed: bundled Prism 0.18.4 extracts and speaks with `MORSE_PRISM_LIB` unset in the manual
and opt-in speech runs; NVDA
backend `features=0x1000000000000b5`; SAPI backend lists voices, sets rate and volume, reports
speaking, pauses, resumes and stops. NVDA correctly returns `NOT_IMPLEMENTED` for controls it
does not expose. The `morse speech` command imports `internal/speech` and therefore embeds the
DLLs in the shipped binary; the browser/Wails workspace exposes read-aloud in Chat tools and with Alt+R.

### Encrypted store

`go test ./internal/store -v` proves encrypted DB bytes, requires an open WAL and scans it for
plaintext, then proves restart, session storage and wrong-key rejection. `PRAGMA temp_store`
reads 2 (MEMORY); the VFS also documents temporary-file encryption, but its temp-file bytes are
not directly tested.

### Voice

`go test ./internal/voice -v` round-trips Opus frames and an Ogg/Opus stream. Capture, playback
and CPU numbers are not measured yet.

### htmx in Chromium

The demo now sends three finite events with ids and honors `Last-Event-ID`. A Chromium run
appended exactly 3 messages, kept `role="log"` and `aria-live="polite"`, and left focus on the
"Back to the home page" link. This proves the htmx transport and focus contract; the screen-reader
announcement itself still needs NVDA/Narrator.

### Wails

`bin/morse.exe wails` starts the Wails v3.1.0 shell, loads the local HTTP server and logs
WebView2 initialization. `-demo` loads `/demo/live`; `-miniapp-url` opens a second named
window. `go test ./internal/ui` covers the live markup and finite SSE stream. The screen-reader
behavior in both windows is still a manual test.

### Telegram

`go test ./internal/telegram` covers the encrypted `session.Storage` adapter, dialogs,
history/send, `WatchPeer` update mapping, search, actions and media helpers. `telegram.Run`
keeps the client alive for its callback, and `morse chats` fetches dialogs through
`messages.getDialogs`. `morse login` and `morse chats` fail with a clear message when
credentials are absent; `MORSE_DB_KEY_FILE` avoids putting the key in shell history. No live
sign-in has been performed because no test account credentials were supplied.

## Exit blockers

1. **Live Telegram proof.** A dedicated test account and its own API ID/hash are needed for
   login, chat list, send and receive. The send/history commands and `WatchPeer` update stream
   now exist; the live proof still needs a dedicated account and manual observation. Phase 0
   stays open until the live proof runs. Never use a primary account.
2. **Mini App bridge.** A separate Wails window exists, but Telegram `initData`, the
   transparent-webview bridge and third-party accessibility limits are unresolved.
3. **Manual screen-reader pass.** NVDA and Narrator must confirm the htmx live region, focus
   return, Wails focus after Alt+Tab, and Prism output. The exact steps are in
   [MANUAL-TESTS.md](MANUAL-TESTS.md).
Opus capture/playback and CPU measurement are Phase 4 work; Phase 0 only proves the pure-Go
codec and Ogg container.

Full CI run `47804795163` ran Test on all three OSes, Race, Lint, Workflow lint, Security and
Docs, and the gate passed. Phase 1 was started under the 2026-12-07 waiver while the remaining
items stay open. The code and tests for the completed parts are on main.
