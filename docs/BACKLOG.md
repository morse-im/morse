# Remaining work

This is the single checklist for finishing MORSE. It records what is done, what is partial and
what must still be verified. It is deliberately blunt: a phase is not done because code exists.

## Current state

- Phase 0: Prism, encrypted SQLite, htmx SSE and basic gotd login/chats exist. Live Telegram
  send/receive, manual screen-reader and the Mini App bridge remain open. Phase 1 was started
  under the user's explicit 2026-12-07 waiver; this does not sign off Phase 0.
- Phase 1: foundation and accessible shell are documented in [PHASE1.md](PHASE1.md).
- Phase 2: account metadata, the `/accounts` switcher, per-session token/CSRF, local removal,
  server-side Telegram sign-out, active-account labels, per-account Ghost Mode preference and
  two-account handler isolation tests exist; other per-account preferences and live two-account
  proof remain open.
- Phase 3 includes continuous history, incoming updates, in-chat search, message actions,
  encrypted local drafts, uploads/downloads, voice notes, and forum topic browsing, paged
  topic history and topic sends/replies. Topic-scoped search/live updates, folders, durable
  gap recovery and live Telegram verification remain open.
- Phase 4 includes Prism read-aloud with backend-gated pause/resume, rate, volume and voice
  controls, recorded voice notes and Ogg/Opus playback, microphone device selection,
  per-account auto-read of incoming live messages with per-chat pause/resume, and Read aloud
  from here in the message-actions dialog. Prism queue management, advanced auto-read/per-chat
  keyword rules, always-on background auto-read and CPU measurements remain open.
- Phase 5 includes encrypted dialog and text archives with offline fallback, per-account Ghost
  Mode for read-receipt refusal, silent sends and hidden upload progress, and anti-recall
  preservation of deleted messages and edit history. Deleted chats/media/bot-message retention,
  retention policies, overrides and the privacy review remain open.
- Phase 6 includes bot command insertion. Phase 7 has not started. Phases 8–9 are deferred.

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
- [x] Server-side sign-out from the accounts page revokes the current Telegram session and
      then removes the local account.
- [x] Per-account Ghost Mode preference stored in encrypted settings and edited on the
      accounts page.
- [ ] Remaining per-account preferences (for example, startup account selection).
- [ ] Enforce the 12-account limit in the UI, not only the store.
- [x] Per-session token and CSRF protection for local HTTP routes.
- [x] Session isolation tests across two accounts.
- [ ] Two live-account end-to-end test: login, switch, read and send from each account.
- [x] Visible active-account indicator with display name and ID in a status element on the
      accounts and chats pages.

## Phase 3 — messaging

- [x] CLI `morse send` and `morse history` with peer/limit validation; live proof still pending.
- [ ] First live Phase 0 proof: send one text and receive one through an update/poll path.
- [x] Keyboard chat navigation, unread badges and explicit mark as read.
- [x] Pin, unpin, mute and unmute through Chat options.
- [ ] Chat folders and live unread count updates.
- [x] Continuous history, anchored scrolling and keyboard replies.
- [x] Save draft text and reply targets locally by account and chat across reloads.
- [x] Local day headings, continuous dialog loading and browser focus on new messages.
- [ ] Non-forum reply threads, topic-scoped search and topic-filtered live updates.
- [x] Send text and reply to a message.
- [x] Message action dialog for forwarding, editing, deleting and reacting.
- [x] In-chat Telegram search with paginated results and a jump to the selected message.
- [x] Document upload controls with progress and cancellation.
- [x] Document upload/download controls, progress and cancellation.
- [x] Voice note recording, playback and upload through the pure-Go Opus path.
- [ ] Video notes and full attachment serving.
- [x] Forum topic browsing, paged topic history and topic sends/replies (live Telegram
      verification remains user-dependent).
- [x] Receive/update loop, reconnect, gap recovery and duplicate suppression.
- [ ] Durable synchronization after prolonged disconnections, update-gap recovery and live
      edited/deleted message events.
- [x] Encrypted local archive for dialogs and text messages, with an offline fallback.
- [ ] Media cache limits and offline media.
- [ ] Accessible names, roles and announcements for every message action.
- [ ] Screen-reader notes for new actions (unit, command and browser fixtures exist).
- [x] Chat workspace keyboard smoke and axe-core checks in Edge.
- [x] Axe-core audits for the accounts page, message-actions/edit dialogs, edit history,
      preserved deleted messages, drafts with reply target, keyboard shortcuts dialog, voice
      preview/sent states and voice playback controls in browser fixtures.
- [ ] Extend HTML validation and heading-order checks to the remaining screens (home, live
      demo and search dialog).

## Phase 4 — voice and speech

- [x] Voice message playback and recording through the pure-Go Opus path.
- [x] Flush the Opus encoder lookahead on Ogg close and test the final input samples.
- [ ] Sync the Wails window title on every page navigation, not only the demo.
- [x] Read the focused message with Prism and stop speech from the conversation.
- [x] Prism pause/resume, rate, volume and voice controls, gated by backend capabilities;
      braille output follows the screen reader.
- [ ] Prism speech queue and automatic queue management.
- [x] Per-account Prism auto-read for incoming messages in open chat live streams, with a
      per-chat pause/resume override in Chat tools.
- [x] Read aloud from here in the message-actions dialog sends the selected and following
      loaded non-deleted messages to Prism.
- [ ] Advanced auto-read rules and per-chat keyword rules.
- [ ] Always-on auto-read for chats without an open live stream.
- [x] Microphone permission/error states.
- [x] Microphone device selection in the voice-note controls, remembered per browser.
- [ ] CPU/latency measurements on a low-end machine.

## Phase 5 — privacy and preservation

- [x] Ghost Mode read receipts: Mark as read is refused with an explanation and sends no read
      receipt while the per-account preference is on.
- [x] Ghost Mode send without sound: sent messages and topic replies use Telegram's silent flag.
- [x] Online status, typing indicators and story views are never sent by MORSE in this build;
      any future feature adding them must check Ghost Mode first.
- [x] Ghost Mode hides upload progress values; the upload control only reports that sending
      is in progress and withholds percentages.
- [x] Anti-recall: deleted messages move into an encrypted archive and appear in history as
      "Deleted message preserved locally" with the original text and no reply/action controls.
- [ ] Deleted chats, disappearing media and bot messages.
- [x] Edit history: previous text versions are recorded encrypted on edits and shown in the
      message-actions dialog from archived revisions.
- [ ] Archive retention policies and limits.
- [ ] Per-chat overrides and clear warnings about what Telegram still sees.
- [x] Store, request-mapping, handler and adapter tests for the Ghost Mode subset.
- [ ] Remaining mode tests and the privacy review.

## Phase 6 — notifications, bots and business

- [ ] Notification center, per-chat rules, Telegram sounds, grouping and Prism read-aloud.
- [x] List available bot commands and insert a selection into the draft.
- [ ] Bot keyboards, inline bots and Mini Apps.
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
- [x] Pin third-party GitHub Actions to full commit SHAs with version comments (Dependabot
      maintained), the review action to its real v5.0.1 tag, GoReleaser to v2.20.6 and
      golangci-lint to v2.16.0.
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
- [x] Flush the Opus encoder lookahead so the final 312 input samples are not trimmed.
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
