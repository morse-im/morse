# Phase 5 — privacy and preservation status

Last checked: 2026-12-22. Ghost Mode read-receipt suppression and silent sending are
implemented as a per-account preference. Anti-recall and edit history remain open.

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
- MORSE never sends online-status, typing or story-view updates in this build, so there is
  nothing to hide there yet; a future feature adding them must check Ghost Mode first.
- Tests cover store round-trip/isolation/validation, silent send request mapping and replies,
  account-page form/validation, mark-read refusal and the chat-service adapter.

## Remaining

- Hide upload progress in Ghost Mode.
- Anti-recall: deleted messages, deleted chats, disappearing media and bot messages.
- Edit history and archive retention policies.
- Per-chat overrides and clear warnings about what Telegram still sees.
- Remaining mode tests and the privacy review.
- Live Telegram verification of silent delivery and read-receipt refusal remains manual and
  requires a dedicated test account.
