# Review loop

MORSE uses four independent, read-only reviewers. They audit the whole repository, not one folder:
all code, tests, workflows, scripts, plans and documentation.

## Blind protocol

Each reviewer receives only the repository path and this instruction: inspect everything, find real
problems, report evidence, do not edit. They are not told the phase, the backlog, known blockers, or
what to look for. This keeps the four passes independent and makes repeated findings meaningful.

The four passes use the same instruction. Differences in what they notice are useful; identical
findings are corroboration, not wasted work.

## Rules

- Read-only: no edits, commits, branch changes or generated files.
- Inspect all documents, root files, packages under `internal/` and `cmd/morse`, workflows and
  scripts. Large files may be sampled, but the reviewer must list what was not inspected.
- Report only real defects, contradictions, missing pieces and false claims.
- Every finding needs severity P0-P3, `file:line`, evidence and a concrete fix.
- Do not repeat an item already listed as open in `BACKLOG.md` unless its status is wrong.
- If a reviewer finds no new real issue, it says exactly `NO REAL FINDINGS` and lists what it
  checked.

## Stop condition

The loop stops only after **two consecutive rounds in which all four reviewers say
`NO REAL FINDINGS`**, with no open P0/P1/P2 findings and a green `CI gate`. A single clean round
is not enough; it may be sampling luck.

## Round log

| Round | Date | Scope | Result |
| --- | --- | --- | --- |
| 1 | 2026-12-07 | Phase 0-2 targeted start | Docs: 8 findings fixed in `27b413a`; code/security/a11y pending |
| 2 | 2026-12-07 | Four blind whole-repository audits | In progress |

Every fixed finding gets a normal commit with its proof. Unfixed items are added to
[BACKLOG.md](BACKLOG.md); they do not disappear because a reviewer stopped mentioning them.
