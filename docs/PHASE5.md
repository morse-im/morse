# Phase 5 — privacy and preservation status

Last checked: 2026-12-22. Ghost Mode read-receipt suppression, silent sending, hidden
upload-progress values, anti-recall preservation of deleted messages and edit history are
implemented. Deleted chats, disappearing media, bot messages and retention policies remain
open.

## Implemented

- `store.Privacy` and `store.SavePrivacy` keep `PrivacySettings{GhostMode}` in encrypted
  settings under `privacy:<accountID>`; defaults are off, account IDs are validated and the
  value is isolated per account.
- The accounts page has a **Privacy and preservation** form (`POST /accounts/privacy`)
  protected by the session token, CSRF check and active-account check. The saved value is
  rendered back as the checkbox state.
- With Ghost Mode on, sent messages and forum topic replies set `Silent=true` in Telegram's
  `messages.sendMessage` request.
- With Ghost Mode on, **Mark chat as read** is refused with HTTP 409 and an explanation from
  the local server; no read-history request is sent and the chat tool announces the refusal.
- With Ghost Mode on, the chat upload control hides the progress bar and percentages and only
  announces that the document is uploading or being sent; the Cancel control remains available.
- MORSE never sends online-status, typing or story-view updates in this build, so there is
  nothing to hide there yet; a future feature adding them must check Ghost Mode first.
- Store migration 7 adds the encrypted `deleted_messages` table. `RemoveArchivedMessage`
  copies a cached message there before removing it from active history; repeated deletion is
  idempotent and uncached messages are a no-op.
- History reads merge preserved deleted messages into the loaded range and the offline
  fallback. The workspace renders a note "Deleted message preserved locally", keeps the
  original text, and hides reply, action, download and audio controls. Deleting in the browser
  transforms the row in place and keeps keyboard focus.
- Store migration 8 adds `message_edits`. Updating cached text through history refresh or
  `EditArchivedMessage` records the previous text encrypted when it changes; `MessageEdits`
  returns revisions oldest first with validation.
- `GET /chats/edits` serves archived revisions for the active account and peer as JSON.
  The message-actions dialog offers **Show edit history**, listing earlier versions with
  an accessible ordered list and status message, or explaining that none are saved.
- Tests cover store round-trip/isolation/ordering/limits, archive migration version, service
  merge boundaries, handler markup, handler validation, and the Edge message-action fixture
  including edit history.

## Remaining

- Anti-recall: deleted chats, disappearing media and bot messages.
- Archive retention policies and limits.
- Per-chat overrides and clear warnings about what Telegram still sees.
- Remaining mode tests and the privacy review.
- Live Telegram verification of silent delivery and read-receipt refusal remains manual and
  requires a dedicated test account.
