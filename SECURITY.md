# Security policy

## Supported versions

MORSE is pre-alpha and has no released versions yet. Security fixes will be provided for the
latest release once releases begin.

## Reporting a vulnerability

Please do not open a public issue for security problems. Use GitHub's private vulnerability
reporting:

1. Open the **Security** tab of this repository.
2. Choose **Report a vulnerability**.
3. Describe the issue, the affected component and the steps to reproduce it.

If private reporting is unavailable, open a minimal public issue asking the maintainer for a
private channel. Do not include secrets, session files, message contents or reproduction details
in that issue.

We will acknowledge a report as soon as possible, investigate it, and coordinate disclosure
after a fix is available.

## Scope

Security-relevant areas include:

- storage and encryption of the Telegram session;
- handling of `api_id` and `api_hash`;
- the local HTTP server, loopback bind and Host validation;
- injection into rendered HTML;
- dependency and build supply chain;
- update and release integrity.

## Current limitations

- The local server has no per-session token or CSRF protection. It refuses non-loopback binds and
  rejects non-loopback `Host` values, but it must not be exposed through a proxy or port forward.
- The archive key is read from `MORSE_DB_KEY` (or `MORSE_DB_KEY_FILE`) during development. The
  OS keystore is planned. Avoid putting the key in shell history; use the key file. On non-Windows
  systems the file must not be readable by group/others (for example `chmod 600`), and MORSE
  refuses to load it otherwise.
- The encryption VFS provides confidentiality, not authenticated encryption. There is no
  application-level MAC yet.
- SQLite temporary storage is forced to memory. The WAL and main database are encrypted.
- Releases are not signed and there is no updater. Do not treat `checksums.txt` as an
  authenticity proof; it only detects corruption.
- GitHub Actions currently use major version tags. Full SHA pinning is planned.

## Handling secrets

- Never commit `api_id`, `api_hash`, session databases or login codes.
- Never paste a real session or message history into an issue.
- MORSE does not operate a server and does not collect telemetry.
