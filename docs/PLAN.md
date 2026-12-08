# Plan

MORSE is a full Telegram client for blind and low-vision users, not a reduced MVP. This document
records the scope, phases and risks. It is intentionally implementation-oriented.

## 1.0 scope

Included:

- private chats, groups, channels, forums and topics;
- text, media, files, voice messages and video notes;
- reactions, replies, forwards, edits, deletions, pins, folders, drafts and search;
- Ghost Mode: read receipts, online, typing, upload progress, story views, send without sound,
  scheduled messages and remember-ghost-read;
- anti-recall: deleted messages, deleted chats, disappearing media, bot messages and edit history;
- local archive: text and metadata indefinitely, media on demand with cache limits;
- notification center, per-chat rules, Telegram sounds, grouping and optional Prism read-aloud;
- bots, inline bots, bot keyboards, commands and Mini Apps;
- Business features: quick replies, greeting/away, business hours, location/links, auto-answers
  and business profile;
- up to 12 accounts connected at the same time.

Later phases:

- calls, stories, payments, Stars and Premium;
- translation and proxies;
- macOS, Linux, Android and iOS.

Not supported:

- secret chats (the selected gotd/td stack does not implement them);
- official Telegram Desktop API credentials.

## Prior art

The feature set is informed by [Telegram Desktop](https://github.com/telegramdesktop/tdesktop),
[AyuGram Desktop](https://github.com/AyuGram/AyuGramDesktop) and its continuation
[SleepyGram](https://github.com/slpkbt/SleepyGram). Ghost Mode, anti-recall, local archive and
edit-history ideas are credited to those projects. See [NOTICE.md](../NOTICE.md).

## Technical decisions

- Go, one binary; no cgo in desktop builds.
- Server-rendered HTML with templ, htmx and SSE.
- Two shells: browser app mode and Wails v3. Both load the local HTTP server; Wails AssetServer
  is not used because it cannot stream responses.
- gotd/td directly for authentication, sessions, updates and raw API access. gotgproto is
  deferred: beta22 cannot inject the encrypted session storage and pins an older gotd.
- Pure-Go SQLite with a page-level encryption VFS (Adiantum); OS keystore integration is planned,
  while current builds use an environment key or key file.
- Prism loaded through purego; no fallback speech backend.
- Pure-Go Opus for voice messages.
- GPL-3.0.
- Documentation in English; UI in English and Russian.

## Phase 0 status

Completed spikes: Prism through purego with feature-gated screen-reader controls, backend
selection and braille output; encrypted pure-Go SQLite; pure-Go Opus with an Ogg container;
Wails v3 loading the local server; htmx 4 SSE with an accessible live region; and a gotd sign-in
command plus `morse chats` with the session stored in the encrypted archive.

The honest exit checklist lives in [PHASE0.md](PHASE0.md). Phase 1 was explicitly allowed to
start on 2026-12-07 while the remaining blockers stay tracked in [BACKLOG.md](BACKLOG.md).
Opus capture/playback moved to Phase 4; gotgproto was deferred because it cannot inject our
encrypted session storage, so gotd is used directly.

## Phases

### Phase 0 — feasibility spikes

1. Prism through purego: load the library, speak, stop, pause, rate, voices.
2. Encrypted pure-Go SQLite: open, write, restart, verify WAL and temp encryption.
3. Pure-Go Opus: encode/decode and Ogg/Opus round-trip (capture, playback and CPU are Phase 4).
4. Wails window loading the local server with SSE; NVDA/Narrator manual check is pending
   (see [PHASE0.md](PHASE0.md)).
5. htmx 4 SSE: live message, announcement, focus behavior.
6. gotd: login, reuse the encrypted session, fetch chats and send; live receive is pending
   (see [PHASE0.md](PHASE0.md)).
   gotgproto is deliberately deferred because it cannot inject the encrypted session store.
7. Mini App in a separate Wails window (blocked by the Wails webview bridge; see PHASE0.md).

### Phase 1 — foundation

Repository layout, configuration, logging with rotation, migrations, local server, templ layout,
accessible shell and CI. Status and evidence: [PHASE1.md](PHASE1.md).

### Phase 2 — accounts

Up to 12 accounts, encrypted sessions, login, account switching. Core and remaining UI work:
[PHASE2.md](PHASE2.md).

### Phase 3 — messaging

Chats, history, sending and receiving, forums, media, search, drafts, reactions, edits, deletions
and folders.

### Phase 4 — voice and speech

Voice playback and recording, Ogg/Opus, Prism queue and settings, auto-read.

### Phase 5 — privacy and preservation

Ghost Mode, anti-recall, edit history, deleted chats, disappearing media and archive retention.

### Phase 6 — notifications, bots and business

Notification center, per-chat rules, sounds, grouping; bot keyboards, inline bots, commands and
Mini Apps; Business features.

### Phase 7 — 1.0 hardening

Accessibility audit, performance, security, signed updates and the portable release.

### Phase 8 - macOS and Linux (deferred)

Not part of the current 0-7 scope. Wails purego builds where available; Chromium shell fallback
for Orca, when this phase starts.

### Phase 9 - Android and iOS (deferred)

Not part of the current 0-7 scope. Wails mobile is experimental and cgo is allowed only here.

## Acceptance

A blind user with NVDA or Narrator can sign in, switch accounts, read private chats, groups,
channels and forums, send text, media and voice messages, play voice messages, react, reply,
forward, edit, delete, search, manage folders and notifications, enable Ghost Mode, open deleted
and edited messages, use Prism read-aloud, open a Mini App and configure Business features —
without touching a mouse. Every action is announced and focus is predictable.

## Risks

- gotgproto is beta and gotd is low-level; isolate both behind interfaces and test updates
  carefully.
- Prism through purego may expose ABI or callback issues; spike it first.
- Pure-Go SQLite encryption may be slower than SQLCipher; benchmark early.
- htmx 4 SSE is new; vendor it and keep a pinned fallback.
- Wails plus localhost plus SSE plus screen readers must be verified on Windows before building
  the full UI.
- Twelve simultaneous accounts consume resources; profile and cap media work.
- Mini Apps are third-party Web Apps with limited accessibility; document the limits.
- Telegram rate limits and ToS must be respected; never ship official API credentials.
- GPL-3.0 and the Apple App Store need a separate decision before iOS.
