# Bundled Prism

MORSE bundles the official Prism 0.18.4 Windows x64 dynamic release so a portable binary speaks
without a separate install. The files live in [internal/speech/binaries](../internal/speech/binaries):

| File | Purpose |
| --- | --- |
| `prism.dll` | Prism API |
| `SpeechCore.dll` | screen-reader and speech abstraction |
| `SRAL.dll` | screen-reader access layer |
| `tolk.dll` | Tolk backend |
| `UniversalSpeech.dll` | UniversalSpeech backend |

`SHA256SUMS` records the hashes and `LICENSE` is the MPL-2.0 text. The build embeds the DLLs;
on first use MORSE extracts them into `%LOCALAPPDATA%\morse\prism\0.18.4` and loads
`prism.dll` from there.

## Resolution order

1. `MORSE_PRISM_LIB` (development override).
2. A Prism library next to `morse.exe`.
3. The embedded copy extracted into the user cache.

If all fail, `OpenDefault` returns `ErrUnavailable`. The chat reports a speech error and
remains usable. There is no browser speech fallback.

## Reading a message

In the browser or Wails, press Alt+Up from the editor to focus the latest message. Move with
Up and Down, then press Alt+R on a message to read its text. Alt+Shift+R stops speech from
within the conversation. The conversation header also offers **Chat tools** with **Read focused
message aloud**, **Stop speech** and the backend controls. The read button uses the last message
focused in that chat.

The controls endpoint (`GET /chats/read-aloud`) reports Prism capability bits and current values.
The UI shows pause and resume only when the backend advertises them, rate only when get and set
rate are supported, volume only when get and set volume are supported, and a voice selector only
when voices can be listed, read and set. Screen-reader backends usually own rate, volume and voice
selection; the chat tools then explain that instead of showing inert controls. Braille output uses
Prism's screen-reader output path and the screen reader's braille settings, not a separate control.

Accounts can enable **Read incoming messages aloud with Prism** per account. While a conversation
live stream is open, new incoming text messages are read through Prism unless that chat is
paused with **Pause auto-read in this chat** in Chat tools; the same control resumes it. The
preference is stored encrypted in the account's settings. In the message-actions dialog,
**Read aloud from here** sends the selected message and following non-deleted loaded messages to
Prism in one request; the chat status announces that reading started. Always-on background
auto-read and advanced per-chat keyword rules remain planned.

Each read interrupts the previous utterance. Prism-side queue management remains planned. The
`morse speech` command is also available for reading text from the command line and accepts
`-rate` and `-volume`.

## Why embedding

- A portable ZIP works without loose DLLs.
- The bundled copy's version is checked by `TestPrismBundled` when a Prism backend is
  available; adjacent or `MORSE_PRISM_LIB` override libraries are not version-checked.
- The cache path is versioned, so an upgrade cannot overwrite a DLL that Windows has loaded.

## Updating

1. Download the official Windows x64 **dynamic release** ZIP from
   <https://github.com/ethindp/prism/releases>.
2. Verify the release hash before unpacking. The updater checks it against the ZIP, copies only
   the five supported DLLs and regenerates `SHA256SUMS`; CI verifies that file before building.
3. Run:

   ```powershell
   scripts/update-prism.ps1 -Zip <path> -Version <version> -Sha256 <release-sha256>
   ```

4. Update `BundledPrismVersion` in `internal/speech/prismdata_windows.go`.
5. Check the Prism C API for changed symbols; update `internal/speech/prism.go` if needed.
6. Run:

   ```powershell
   go test ./internal/speech
   go test ./internal/speech -run TestPrismBundled -v
   ```

   `TestPrismBundled` must report the new version and feature mask with `MORSE_PRISM_LIB` unset.
  For a bundled speech smoke test, set `MORSE_PRISM_SPEAK=1`; for the manual test, run
  `morse speech` with `MORSE_PRISM_LIB` unset.
7. Commit the DLLs, `VERSION`, `SHA256SUMS`, `LICENSE`, version constant and binding changes
   together.

Do not bundle debug builds, import libraries, headers or CMake files. Prism is MPL-2.0; keep its
license next to the binaries and in [NOTICE.md](../NOTICE.md).

## Platform support

Only Windows x64 is bundled today. Prism also ships Linux and macOS libraries; add those as
separate embedded directories only when the corresponding MORSE shell is tested, so an untested
binary is never presented as supported.
