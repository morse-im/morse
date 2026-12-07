# Phase 2 — accounts status

Last checked: 2026-12-07. Phase 2 is not complete as a user-facing feature yet.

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

## Still open

- Account switcher UI with keyboard and screen-reader semantics.
- Per-account settings and last-used account on startup.
- Explicit sign-out/removal and session revocation.
- Per-session token and CSRF protection for local HTTP routes.
- End-to-end tests with two live accounts.
- UI indication of which Telegram account is active.

These items are tracked in [BACKLOG.md](BACKLOG.md). Phase 3 can start on the CLI/backend, but
the account UI is required before 1.0.
