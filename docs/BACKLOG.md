# Remaining work

This is the single checklist for finishing MORSE. It records what is done, what is partial and
what must still be verified. It is deliberately blunt: a phase is not done because code exists.

## Current state

- Phase 0: Prism, encrypted SQLite, htmx SSE and basic gotd login/chats exist. Live Telegram
  send/receive, manual screen-reader and the Mini App bridge remain open. Phase 1 was started
  under the user's explicit 2026-12-07 waiver; this does not sign off Phase 0.
- Phase 1: foundation and accessible shell are documented in [PHASE1.md](PHASE1.md).
- Phase 2: account metadata, the `/accounts` switcher, per-session token/CSRF and handler
  tests exist; live two-account proof and server sign-out remain open.
- Phase 3: the headless send/history core, dialog/message mapping, a basic accessible chat list,
  conversation view and send form exist. Dialog and text-message pages are archived in the encrypted
  database and used when Telegram is unreachable. A Telegram update watcher streams new messages for the
  selected peer, and scrolling up loads earlier rows in place. Full gap recovery,
  additional actions and media remain open. Phase 5 archive storage and offline fallback exist;
  Ghost Mode, anti-recall semantics and media retention remain open. Phases 4, 6 and 7 are not
  started; phases 8–9 are deferred.

## Phase 0 — feasibility blockers

- [ ] Live Telegram: sign in with a dedicated test account, reuse the encrypted session, list
      chats, send a text message and receive one. Never use the primary account.
- [ ] Run the NVDA/Narrator checklist in [MANUAL-TESTS.md](MANUAL-TESTS.md): live announcements,
      focus retention, Wails focus after Alt+Tab, login prompts.
- [x] Opus codec/Ogg round-trip. Capture, playback and CPU measurement move to Phase 4.
- [ ] Mini App: resolve `initData` and the transparent webview bridge; otherwise record an explicit
      product waiver and keep the external-window fallback.

## Phase 2 — accounts

- [x] Store tests for account metadata, 12-account limit and most-recent ordering.
- [x] `morse accounts` command tests (the command is documented in README and PHASE2).
- [x] Account switcher in the UI, keyboard and screen-reader accessible.
- [x] Explicit local account removal from the account page, with confirmation; it does not revoke
      the server-side Telegram session.
- [ ] Per-account settings and a server-side sign-out that revokes the Telegram session.
- [ ] Enforce the 12-account limit in the UI, not only the store.
- [x] Per-session token and CSRF protection for local HTTP routes.
- [ ] Session isolation tests across two accounts.
- [ ] Two live-account end-to-end test: login, switch, read and send from each account.
- [ ] Visible and announced indicator of the active Telegram account.

## Phase 3 — messaging

- [x] CLI `morse send` and `morse history` with peer/limit validation; live proof still pending.
- [ ] First live Phase 0 proof: send one text and receive one through an update/poll path.
- [ ] Chat list with folders, unread counts, pins, mute state and keyboard navigation.
- [x] Continuous history, anchored scrolling, per-window drafts and keyboard replies.
- [x] Local day headings, continuous dialog loading and browser focus on new messages.
- [ ] Thread and topic context.
- [x] Send text and reply to a message.
- [ ] Forward, edit, delete and react.
- [ ] Media, files, voice notes, video notes, downloads and upload progress.
- [ ] Message search, persistent drafts, pins, forums and topics.
- [ ] Receive/update loop, reconnect, gap recovery and duplicate suppression.
- [x] Encrypted local archive for dialogs and text messages, with an offline fallback.
- [ ] Media cache limits and offline media.
- [ ] Accessible names, roles and announcements for every message action.
- [ ] Tests: unit, command, browser focus and screen-reader notes.
- [x] Chat workspace keyboard smoke and axe-core checks in Edge.
- [ ] Extend HTML and heading-order checks to all other screens.

## Phase 4 — voice and speech

- [ ] Voice message playback and recording through the pure-Go Opus path.
- [x] Flush the Opus encoder lookahead on Ogg close and test the final input samples.
- [ ] Sync the Wails window title on every page navigation, not only the demo.
- [ ] Prism queue, stop/pause/resume, rate, volume, voice and braille settings.
- [ ] Auto-read rules, per-chat overrides and “read from here”.
- [ ] Microphone permission/error states and device selection.
- [ ] CPU/latency measurements on a low-end machine.

## Phase 5 — privacy and preservation

- [ ] Ghost Mode: read receipts, online, typing, upload progress, story views and send without
      sound.
- [ ] Anti-recall: deleted messages, deleted chats, disappearing media and bot messages.
- [ ] Edit history and archive retention.
- [ ] Per-chat overrides and clear warnings about what Telegram still sees.
- [ ] Tests for each mode and a privacy review.

## Phase 6 — notifications, bots and business

- [ ] Notification center, per-chat rules, Telegram sounds, grouping and Prism read-aloud.
- [ ] Bot keyboards, inline bots, commands and Mini Apps.
- [ ] Business: quick replies, greeting/away, business hours, location/links, auto-answers and
      business profile.
- [ ] Accessibility review of bot and business forms.

## Phase 7 — 1.0 hardening

- [ ] Full accessibility audit with NVDA and Narrator.
- [ ] Performance and memory profile with several accounts.
- [ ] OS keystore integration; the current builds use `MORSE_DB_KEY`/`MORSE_DB_KEY_FILE`.
- [ ] Application-level authentication/MAC for credentials and session records; the VFS provides
      confidentiality but not authenticated encryption.
- [ ] Directly test encrypted VFS temporary-file bytes under a forced temp-spill workload.
- [ ] Security review, local token/CSRF, secret handling and dependency audit.
- [ ] Pin third-party GitHub Actions and release tools to full commit SHAs.
- [ ] Signed updates and a reproducible portable Windows release.
- [ ] Release notes, installer checks, rollback and support docs.
- [ ] Final [PHASE0.md](PHASE0.md) and phase evidence review.

## Phase 8 — macOS and Linux (deferred after Phase 7)

These items are not part of the current 0-7 scope; they are recorded for later.

- [ ] Wails purego build or Chromium fallback.
- [ ] Bundle and test Prism shared libraries for Linux/macOS, or explicitly scope read-aloud to
      Windows.
- [ ] Orca and VoiceOver manual checks, including Prism output if the platform bundle is added.
- [ ] Packaging and update path.

## Phase 9 — Android and iOS (deferred after Phase 7)

These items are not part of the current 0-7 scope; they are recorded for later.

- [ ] Wails mobile experiment; cgo is allowed only here.
- [ ] TalkBack/VoiceOver checks.
- [ ] Decide the App Store/GPL conflict before any iOS release.

## Review follow-ups

- [x] CI path filters cover scripts, bundled Prism DLLs and shell/PowerShell files.
- [x] Windows arm64 release is excluded until Prism ships arm64 DLLs.
- [x] Browser and release paths use absolute executables; Windows PATH hijack removed.
- [x] Ogg granule includes the Opus pre-skip; writes after EOS and close without EOS fail.
- [x] Store rejects newer schemas, first-run DDL is idempotent and backfill respects 12 accounts.
- [x] Prism cache verifies SHA-256; Prism version is cached before unload.
- [x] `morse speech` links Prism into the production binary; CI checks the dependency edge.
- [x] Terminal output sanitizes remote control and bidi characters.
- [x] Release archives include the Prism MPL and htmx BSD licenses.
- [x] Wails single-instance window pointer is synchronized; Mini App URLs are HTTP(S)-only;
  Wails strips MORSE_* secrets, propagates local-server failure, and rejects -open=false.
- [x] send -text-file avoids private text in process arguments.
- [x] Store and log files are tightened to owner-only permissions on Unix.
- [x] Release archives include a generated third-party notice bundle; embedded DLL checksums are
  no longer shipped without the DLLs.
- [ ] Wails with a fixed occupied -addr fails before single-instance focus; use the default
  ephemeral port when relying on second-instance focus.
- [ ] Flush the Opus encoder lookahead so the final 312 input samples are not trimmed.
- [ ] Test Prism cache extraction under two concurrent instances and a locked DLL.
- [ ] Implement Windows notification worker without the known COM RoInitialize thread-mode error.
- [ ] Add a cipher flag if AES-XTS should be reachable from the CLI; otherwise keep Adiantum-only.
- [ ] Live NVDA/Narrator and Telegram proofs remain user-dependent.

## Cross-cutting

- [ ] Keep English docs and English/Russian UI strings in sync.
- [ ] Run `scripts/check.sh` and the manual checklist before every release.
- [ ] Keep CI green on Windows, Linux and macOS; never accept skipped jobs as success.
- [ ] Never ship API credentials, keys or unencrypted sessions.
- [ ] Update this file whenever a phase starts or an item is waived.

## Definition of done

A phase is done only when its code, automated tests, docs, accessibility notes and CI evidence
exist, and any item that needs a human screen reader or a live Telegram account is marked
verified or explicitly waived. “It compiles” is not done.
