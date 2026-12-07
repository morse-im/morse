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

If private reporting is unavailable, contact the maintainers through the organization profile
and ask for a private channel. Do not include secrets, session files or message contents in the
first message.

We will acknowledge a report as soon as possible, investigate it, and coordinate disclosure
after a fix is available.

## Scope

Security-relevant areas include:

- storage and encryption of the Telegram session;
- handling of `api_id` and `api_hash`;
- the local HTTP server and its origin checks;
- injection into rendered HTML;
- dependency and build supply chain;
- update and release integrity.

## Handling secrets

- Never commit `api_id`, `api_hash`, session databases or login codes.
- Never paste a real session or message history into an issue.
- MORSE does not operate a server and does not collect telemetry.
