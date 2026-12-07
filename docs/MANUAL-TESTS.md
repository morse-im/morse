# Manual test runbook

These are the checks that cannot be replaced by unit tests. Run them on Windows 10 or 11 with
NVDA and Narrator installed. Record the result in the pull request or in this file.

## 1. Prism

```powershell
# Override smoke test:
$env:MORSE_PRISM_LIB = "C:\path\to\prism.dll"
go test ./internal/speech -run TestPrism -v
# Bundled extraction and load:
Remove-Item Env:MORSE_PRISM_LIB
go test ./internal/speech -run TestPrismBundled -v
# Opt-in embedded speech test:
$env:MORSE_PRISM_SPEAK = "1"
go test ./internal/speech -run TestPrismBundledSpeaks -v
# Read a full sentence through the shipped CLI and the embedded DLLs:
Remove-Item Env:MORSE_PRISM_SPEAK
go run ./cmd/morse speech "MORSE reads this whole sentence through Prism."
```

Expected:

- NVDA reports `screen reader=true` and a feature mask; controls it does not expose return
  `ErrNotImplemented`.
- SAPI reports voices, rate 1.00, volume 0.50 and speaking true.
- The `morse speech` command reads the entire sentence with NVDA and Narrator; it is not
  truncated by the deferred engine close.
- No panic, no access violation, no stuck speech after the test.

## 2. htmx live region

Start the server and open the demo in Edge:

```powershell
go run ./cmd/morse serve -open=false -addr "127.0.0.1:8080"
```

1. Open <http://127.0.0.1:8080/demo/live>.
2. Move NVDA focus to the "Back to the home page" link.
3. Wait for at least three new messages.
4. Confirm the messages are announced in browse mode and focus stays on the link.
5. Repeat with Narrator.

Expected: the log keeps `role="log"`, `aria-live="polite"`, `aria-relevant="additions"`;
focus is not moved; no duplicate initial message.

## 3. Wails shell

```powershell
go run ./cmd/morse wails -demo
```

1. Confirm the window opens at `/demo/live` and messages continue to append.
2. Alt+Tab away and back; confirm WebView focus returns without a mouse.
3. Use the tray **Show MORSE** item; confirm focus is visible.
4. Start a second `morse wails` instance; confirm it focuses the first window instead of opening
   a second one.
5. Repeat with NVDA and Narrator.

Expected: the native window keeps the same live region and focus contract as Edge.

## 4. Telegram login and chats

Use a dedicated test account, never a primary account.

```powershell
$env:MORSE_API_ID = "..."
$env:MORSE_API_HASH = "..."
$env:MORSE_DB_KEY = "..."   # 64 hex characters
go run ./cmd/morse login --account test
go run ./cmd/morse chats --account test --limit 20
```

Expected:

- login prompts for phone, code and 2FA only when needed;
- a second login reuses the encrypted session (no code prompt);
- chats prints names and unread counts, not numeric IDs where a name is known;
- no plaintext session or API hash appears in `data/morse.db`, WAL or logs.

## 5. Automated checks

Run before the manual pass:

```powershell
$env:CGO_ENABLED = "0"
go test -count=1 -shuffle=on ./...
go vet ./...
go tool govulncheck ./...
go tool actionlint
npx --yes markdownlint-cli2@0.24.2
```

## Result record

| Date | Tester | NVDA | Narrator | Prism | Wails | Telegram | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-12-07 | automated | pending | pending | SAPI/NVDA pass | shell/-demo pass | live blocked | Phase 0 audit |

Do not mark a row pass from automation alone. The app's announcement and focus behavior must be
observed with a real screen reader.
