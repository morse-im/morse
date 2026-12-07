#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=0

go tool templ generate
git diff --exit-code
head -n 1 LICENSE | grep -q "GNU GENERAL PUBLIC LICENSE"
test "$(wc -l < LICENSE)" -gt 600
go vet ./...
go list -deps ./cmd/morse | grep -qx 'github.com/morse-im/morse/internal/speech'
go test -count=1 -shuffle=on ./...
go build -trimpath ./...
go mod tidy
git diff --exit-code go.mod go.sum

gofumpt_output="$(mktemp)"
trap 'rm -f "$gofumpt_output"' EXIT
while IFS= read -r -d '' file; do
  case "$file" in
    *_templ.go) continue ;;
  esac
  go tool gofumpt -l "$file" >> "$gofumpt_output"
done < <(git ls-files -z '*.go')
test ! -s "$gofumpt_output"

check_hashes() {
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$1" && sha256sum -c SHA256SUMS)
  elif command -v shasum >/dev/null 2>&1; then
    (cd "$1" && shasum -a 256 -c SHA256SUMS)
  else
    echo "sha256sum or shasum is required" >&2
    exit 1
  fi
}
check_hashes internal/speech/binaries
check_hashes web/static

if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run --timeout=5m
else
  echo "golangci-lint is not installed; CI runs it with version 2.15.0" >&2
  exit 1
fi

go tool govulncheck ./...
go tool actionlint
npx --yes markdownlint-cli2@0.24.2
