# Review loop

MORSE uses four persistent, read-only reviewers. They audit the whole repository, not one folder:
all code, tests, workflows, scripts, plans and documentation. The four are not identical clones;
they use different lenses so the same full tree is examined from four directions.

## Lenses

1. **Product and plan** — does every claim in PLAN, PHASE0-2, BACKLOG and README match the code?
   What is missing before the current phase can be called done?
2. **Correctness and architecture** — package boundaries, Telegram/store/session flows, migrations,
   concurrency, update handling, tests that do not actually prove the claim.
3. **Security, privacy, CI and release** — key handling, local server, credentials, workflows,
   dependency and release paths, false-green CI.
4. **Accessibility and UX** — keyboard paths, focus, ARIA, live regions, screen-reader wording,
   Wails behavior, error and login flows.

Each reviewer must read every document in `docs/`, the root README/AGENTS/SECURITY/NOTICE, every
top-level package under `internal/` and `cmd/morse`, and every workflow/script. They may sample
large files but must say what they did not inspect.

## Rules

- Read-only: no edits, commits, branch changes or generated files.
- Report only real defects and false claims, with severity P0-P3 and `file:line`.
- Do not repeat an item already listed as open in `BACKLOG.md` unless its status is wrong.
- No style-only nits and no invented requirements.
- If a reviewer finds no new real issue in a round, it says exactly `NO REAL FINDINGS` and lists
  what it checked.

## Stop condition

The loop stops only after **two consecutive rounds in which all four reviewers say
`NO REAL FINDINGS`**, with no open P0/P1/P2 findings and a green `CI gate`. A single clean round
is not enough; it may be sampling luck.

## Round log

| Round | Date | Scope | Result |
| --- | --- | --- | --- |
| 1 | 2026-12-07 | Phase 0-2 targeted start | Docs: 8 findings fixed in `27b413a`; code/security/a11y pending |
| 2 | 2026-12-07 | Docs re-check; full-repo sweep starts next | In progress |

Every fixed finding gets a normal commit with its proof. Unfixed items are added to
[BACKLOG.md](BACKLOG.md); they do not disappear because a reviewer stopped mentioning them.
