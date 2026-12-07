#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=0

go tool templ generate
git diff --exit-code
go vet ./...
go test -count=1 -shuffle=on ./...
go build -trimpath ./...
go mod tidy
git diff --exit-code go.mod go.sum

gofumpt_output="$(mktemp)"
trap 'rm -f "$gofumpt_output"' EXIT
git ls-files -z '*.go' | grep -zv '_templ.go' | xargs -0 -r go tool gofumpt -l > "$gofumpt_output"
test ! -s "$gofumpt_output"

(cd internal/speech/binaries && sha256sum -c SHA256SUMS)
(cd web/static && sha256sum -c SHA256SUMS)

if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run --timeout=5m
else
  echo "golangci-lint is not installed; CI runs it with version 2.15.0" >&2
  exit 1
fi

go tool govulncheck ./...
go tool actionlint
npx --yes markdownlint-cli2@0.24.2
