# Phase 2 — accounts status

Last checked: 2026-12-21. The account switcher, local-session security, server-side sign-out
and two-account handler isolation tests are implemented; per-account settings and live
two-account proof remain open.

## Implemented

- The encrypted archive stores sessions per `account_id`; up to 12 local accounts are allowed.
- Migration 3 adds the `accounts` metadata table; migration 4 backfills account rows from
legacy sessions while respecting the 12-account limit.
- `UpsertAccount` validates IDs/names and enforces the 12-account limit; existing accounts can
  still be renamed at the limit.
- `ListAccounts` orders by most recent use; `TouchAccount` records use.
- `morse accounts` lists the registry using only `MORSE_DB_KEY`/`MORSE_DB_KEY_FILE`.
- `morse login --account work` and `morse chats --account work` switch the encrypted session
  bucket.
- Store tests cover round-trip, ordering, limit and update-at-limit.
- `/accounts` provides a keyboard/screen-reader account switcher; the selected account is stored
  in an HttpOnly cookie and shown on the page.
- Every local server process gets a random session token; `/` and other routes require the token
  in the URL or the session cookie. State-changing POSTs require the same CSRF value.
- Handler tests cover token entry, cookie access, CSRF rejection and account selection.
- The accounts and chats pages label the active account with its display name and ID in a
  `role="status"` element, and the selected option stays marked in the switcher.
- Handler tests drive two accounts side by side: dialogs, history and send targets stay
  isolated, stale cross-account requests are rejected, and removing or signing out one account
  leaves the other usable.

## Signing out on Telegram

When the desktop adapter supports it, the accounts page offers **Sign out on Telegram** with an
explicit confirmation checkbox. The handler calls `chatService.SignOut`: `telegram.LogOut`
calls `auth.logOut` to revoke the current session on Telegram's servers, then the local session,
metadata, peer mappings, archived dialogs/messages and drafts are removed in one transaction.
If the remote call fails, local data stays intact so the user can retry. Handler tests cover
success, stale account, missing confirmation, unavailable adapter and backend failure;
`internal/telegram` tests cover the authenticated logout request and its error.

## Removing a local account

The account page can forget the active account after an explicit confirmation. This deletes the
encrypted session, local account metadata, stored peer mappings and cached conversations in one transaction. It does **not** call
Telegram's logout API, so the server-side authorization remains until it is revoked separately.

## Still open

- Per-account settings and an explicit "last used account on startup" preference.
- Enforce the 12-account limit on any future UI account-creation path; the store and legacy
  backfill already enforce it, and the current accounts UI only switches existing accounts.
- End-to-end tests with two live accounts.
- Verify switching between live accounts with open conversations and with NVDA/Narrator
  announcing the account switch.

These items are tracked in [BACKLOG.md](BACKLOG.md). Phase 3 is in progress; the remaining
account items above are still required before 1.0.
