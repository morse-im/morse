# Notices and attribution

MORSE is an independent project. It is not affiliated with, endorsed by, or sponsored by Telegram
Messenger Inc., AyuGram, SleepyGram, or the Telegram Desktop maintainers.

## Prior art and feature research

MORSE's product direction and feature research build on the work of these GPL-3.0 projects:

- [Telegram Desktop](https://github.com/telegramdesktop/tdesktop) — the upstream desktop client
  that both projects below are based on.
- [AyuGram Desktop](https://github.com/AyuGram/AyuGramDesktop) — the source of the Ghost Mode,
  anti-recall, local-history and customization ideas studied for MORSE. AyuGram Desktop is a fork
  of Telegram Desktop.
- [SleepyGram](https://github.com/slpkbt/SleepyGram) — the continuation of AyuGram Desktop. Its
  privacy controls, local archive, deleted-message handling, edit history and notification ideas
  informed the MORSE plan. SleepyGram's repository lists AyuGram Desktop as its parent.

The chat workspace takes inspiration from SleepyGram's
[scroll restoration](https://github.com/slpkbt/SleepyGram/blob/323c740c3a/Telegram/SourceFiles/history/view/history_view_list_widget.cpp)
and [draft handling](https://github.com/slpkbt/SleepyGram/blob/323c740c3a/Telegram/SourceFiles/history/history_widget.cpp).
MORSE implements these interactions with server-rendered HTML and browser APIs.

Feature names such as **Ghost Mode**, **anti-recall** and **local archive** are credited to those
projects. MORSE does not claim authorship of those ideas.

MORSE is a new Go implementation. At the time of writing, this repository does not contain source
code copied from Telegram Desktop, AyuGram Desktop or SleepyGram. If code is adapted later, the
adapted file will keep the original copyright header, the adaptation will be noted in this file,
and the GPL-3.0 obligations will be followed.

## Dependencies

MORSE depends on the following projects. Their licenses apply to their code:

- [Go](https://go.dev/) — BSD-3-Clause.
- [templ](https://github.com/a-h/templ) — MIT.
- [htmx](https://htmx.org/) — BSD-2-Clause.
- [gotd/td](https://github.com/gotd/td) — MIT.
- [Prism](https://github.com/ethindp/prism) — MPL-2.0. Prism routes speech to the active screen
  reader or system TTS. The official Windows x64 DLLs are bundled under
  `internal/speech/binaries` with their license and SHA-256 hashes.
- [Wails](https://github.com/wailsapp/wails) — MIT. The Windows shell uses Wails v3 with a real
  local HTTP server instead of the Wails AssetServer.
- [gosqlite](https://gosqlite.org/) and `gosqlite.org/vfs/crypto` — Apache-2.0.
- [purego](https://github.com/ebitengine/purego) — Apache-2.0.
- [opus-go](https://github.com/kazzmir/opus-go) — BSD-3-Clause.
- [zerolog](https://github.com/rs/zerolog) — MIT.
- [lumberjack](https://github.com/natefinch/lumberjack) — MIT.

The complete dependency list and versions are recorded in `go.mod` and `go.sum`.

## Telegram

"Telegram" is a trademark of Telegram Messenger Inc. MORSE uses the name only to describe the
service this client connects to. MORSE is not an official Telegram client.
