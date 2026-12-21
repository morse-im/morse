#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=1

go tool templ generate
packages=()
while IFS= read -r package; do
  case "$package" in
    */internal/voice|*/internal/store) continue ;;
  esac
  packages+=("$package")
done < <(go list ./...)
go test -race -count=1 -gcflags='modernc.org/...=-d=checkptr=0' -gcflags='github.com/kazzmir/opus-go/...=-d=checkptr=0' "${packages[@]}"
go test -race -count=1 -gcflags='modernc.org/...=-d=checkptr=0' ./internal/store
go test -race -count=1 -gcflags='github.com/kazzmir/opus-go/...=-d=checkptr=0' ./internal/voice
