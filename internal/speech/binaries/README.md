# Bundled Prism

These files are the official Prism 0.18.4 Windows x64 dynamic release:

- `prism.dll`
- `SpeechCore.dll`
- `SRAL.dll`
- `tolk.dll`
- `UniversalSpeech.dll`

Source: <https://github.com/ethindp/prism/releases/tag/v0.18.4>  
License: Mozilla Public License 2.0, see `LICENSE`.  
SHA-256 hashes: `SHA256SUMS`.

The binaries are embedded into the MORSE executable by
`internal/speech/prismdata_windows.go`. At runtime MORSE extracts them to the
user cache under `morse/prism/<version>` and loads `prism.dll` from there.
`MORSE_PRISM_LIB` still overrides the bundled copy for development.

## Updating Prism

1. Download the official Windows x64 dynamic release ZIP for the new version.
2. Verify its SHA-256 against the release page.
3. Run `scripts/update-prism.ps1 -Zip <path> -Version <version> -Sha256 <release-zip-sha256>`.
4. Run `go test ./internal/speech`, then the Windows smoke test with
   `MORSE_PRISM_LIB` unset. The test must report the new version.
5. Commit the DLLs, `VERSION`, `SHA256SUMS`, `LICENSE` and any API changes
   together.

Do not copy debug builds, import libraries or headers into this directory.
