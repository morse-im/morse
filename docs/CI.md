# Continuous integration

CI is split by what changed, not by repository size. The required branch check is **CI gate**;
it is green when every job that applied to the change passed, and when jobs for unrelated paths
were intentionally skipped.

## Trigger matrix

| Change | Detect changes | Test matrix | Race | Lint | Workflow lint | Security | Docs | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Markdown, LICENSE, NOTICE | yes | skipped | skipped | skipped | skipped | skipped | yes | yes |
| Go, templ, web, go.mod | yes | yes | yes | yes | skipped | yes | if docs changed | yes |
| Workflow or local action | yes | skipped | skipped | skipped | yes | skipped | if docs changed | yes |
| Schedule or manual run | skipped | yes | yes | yes | yes | yes | yes | yes |

`CodeQL` ignores documentation-only pushes and pull requests. Dependency review runs only when
`go.mod`, `go.sum` or `.github/dependabot.yml` changes. Both are advisory; **CI gate** is the
required check.

## Action and tool pinning

Third-party GitHub Actions use full commit SHAs with a trailing version comment; Dependabot's
github-actions updater maintains them. Dependency review uses v5.0.1 because the action has no
floating v5 tag. GoReleaser uses the exact v2.20.6 tool release and golangci-lint v2.16.0; other
tools are pinned through go.mod tool directives.

## Why a gate

A path-filtered workflow that never starts leaves its required checks pending. The gate always
starts, requires `success` from every job that the event/path outputs say should run, and fails on
`failure` or `cancelled`. Schedule and manual runs require the complete suite; they do not report
green when everything was skipped. This keeps documentation changes fast without weakening the
code path.

## Path filters

The filters live at the top of [.github/workflows/ci.yml](../.github/workflows/ci.yml):

- `code`: Go, templ, web assets, module files, scripts, bundled binaries, PowerShell/shell
  files, lint/release configuration, `.gitignore`, `.gitattributes`, CODEOWNERS, issue-template
  config and Dependabot config.
- `docs`: Markdown, documentation assets, LICENSE, NOTICE and the Markdown lint config.
- `workflows`: GitHub workflow and local action files.

When a new file type becomes part of the product, add it to `code` and to the relevant job.
When it is documentation, add it to `docs`. Every new job must be added to the gate's `needs`,
its expected-result check, and the `docs/CI.md` matrix.

## Concurrency

CI uses one group per ref and `cancel-in-progress: false`. The running run is never cancelled.
GitHub keeps at most one pending run and may replace it when a newer run is queued, so do not
treat the queue as durable. The gate also fails when a change matches none of the code, docs or
workflow categories.

## Branch protection

Require **only** the job `CI gate`. Do not require the workflow name, individual matrix legs,
`Analyze Go` or `Dependency review`: those are path-filtered or advisory and would leave a
documentation-only PR pending. Fork PRs must be approved by a maintainer before workflows run.
A merge queue is not enabled; if it is enabled, add a `merge_group` trigger and the gate to its
required checks.

## Local checks

Run the same checks before pushing:

```bash
bash scripts/check.sh
bash scripts/check-race.sh
```

Prerequisites: Go 1.27.5, `golangci-lint` v2.16.0, Node.js/`npx` for markdownlint, and bash.
The Lint job verifies `internal/speech/binaries/SHA256SUMS` and `web/static/SHA256SUMS`
independently, and the Release workflow verifies them before building. The Release workflow also
runs tests, vet and golangci-lint before GoReleaser, so a tag cannot publish an untested commit.
Lint and Test run in parallel, so this is not a CI build-order guarantee. Dependabot auto-merge skips
major updates.
The canonical local commands are `bash scripts/check.sh` and `bash scripts/check-race.sh`.
The race script uses cgo and the same checkptr exceptions as CI: modernc SQLite and the
transpiled Opus codec. Both exceptions are passed as separate `-gcflags` flags to the main
application-package run because voice-note tests in `internal/ui` call the Opus encoder through
`internal/voice`. It is not
`go test -race ./...`, because those exclusions matter.
