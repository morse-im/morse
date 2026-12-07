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
| Schedule or manual run | skipped | yes | yes | yes | yes | yes | skipped | yes |

`CodeQL` ignores documentation-only pushes and pull requests. Dependency review runs only when
`go.mod`, `go.sum` or `.github/dependabot.yml` changes. Both are advisory; **CI gate** is the
required check.

## Why a gate

A path-filtered workflow that never starts leaves its required checks pending. The gate always
starts, accepts `skipped` for jobs that do not apply, and fails on `failure` or `cancelled`.
This keeps documentation changes fast without weakening the code path.

## Path filters

The filters live at the top of [.github/workflows/ci.yml](../.github/workflows/ci.yml):

- `code`: Go, templ, web assets, module files, lint and release configuration.
- `docs`: Markdown, documentation assets, LICENSE, NOTICE and the Markdown lint config.
- `workflows`: GitHub workflow and local action files.

When a new file type becomes part of the product, add it to `code` and to the relevant job.
When it is documentation, add it to `docs`.

## Local checks

Run the same checks before pushing:

```bash
go tool templ generate
go vet ./...
go test -count=1 -shuffle=on ./...
go build -trimpath ./...
go tool gofumpt -l .
go tool govulncheck ./...
go tool actionlint
npx --yes markdownlint-cli2@0.24.2
```

Race tests need cgo: `CGO_ENABLED=1 go test -race ./...`. The SQLite and Opus packages use
`-gcflags=...=-d=checkptr=0` in CI because their generated code trips checkptr, not because the
race detector is disabled.
