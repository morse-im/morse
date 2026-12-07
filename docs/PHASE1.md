# Phase 1 readiness

Last checked: 2026-12-07. Phase 1 is the repository foundation, not the Telegram product.

| Item | Status | Evidence |
| --- | --- | --- |
| Repository layout | DONE | <code>cmd/morse</code> and focused <code>internal/</code> packages; no cgo on desktop |
| Configuration | DONE | flags plus <code>MORSE_API_ID</code>, <code>MORSE_API_HASH</code>, <code>MORSE_DB_KEY</code>/<code>MORSE_DB_KEY_FILE</code>; validated at the boundary |
| Logging | DONE | zerolog + lumberjack, <code>-log-dir</code>, <code>-log-level</code>, rotation tests |
| Migrations | DONE | versioned <code>settings</code>, <code>sessions</code>, <code>accounts</code> and account backfill migrations with transactional apply |
| Local server | DONE | loopback-only bind, Host validation, timeouts, CSP and security headers |
| templ layout | DONE | shared layout, skip link, landmarks, 404 page |
| Accessible shell | DONE | semantic home/live pages, visible focus, aria-label on main, finite SSE demo |
| CI | DONE | path-filtered jobs, required <code>CI gate</code>, full schedule/manual run verified |

## Evidence

- <code>go test ./...</code>, <code>go vet ./...</code>, <code>golangci-lint</code>,
  <code>govulncheck</code>, <code>actionlint</code> and <code>markdownlint-cli2</code> pass locally.
- CI run <code>47804795163</code> ran the complete suite on Windows, Linux and macOS and the gate
  passed.
- <code>docs/MANUAL-TESTS.md</code> covers the remaining screen-reader checks.

## Deferred to later phases

- Per-session token and CSRF protection belong with the multi-account UI (Phase 2).
- The chat list, conversation view and composer belong to Phase 3.
- Opus capture/playback and full read-aloud UI belong to Phase 4.

Phase 1 does not claim that the Telegram product is usable yet.
