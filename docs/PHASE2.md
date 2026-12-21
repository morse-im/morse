# Phase 2 — accounts status

Last checked: 2026-12-21. The account switcher and local-session security are implemented;
live two-account proof and account management remain open.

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

## Removing a local account

The account page can forget the active account after an explicit confirmation. This deletes the
encrypted session, local account metadata, stored peer mappings and cached conversations in one transaction. It does **not** call
Telegram's logout API, so the server-side authorization remains until it is revoked separately.

## Still open

- Per-account settings and an explicit "last used account on startup" preference.
- Server-side sign-out and session revocation.
- End-to-end tests with two live accounts.
- Verify switching between live accounts with open conversations.

These items are tracked in [BACKLOG.md](BACKLOG.md). Phase 3 is in progress; the remaining
account items above are still required before 1.0.
