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

If all fail, `OpenDefault` returns `ErrUnavailable`; the UI must disable read-aloud and keep the
rest of the app usable.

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
