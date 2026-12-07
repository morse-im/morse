#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=1

go tool templ generate
go list ./... | grep -Ev '/internal/(voice|store)$' |
  xargs -r go test -race -count=1 -gcflags='modernc.org/...=-d=checkptr=0'
go test -race -count=1 -gcflags='modernc.org/...=-d=checkptr=0' ./internal/store
go test -race -count=1 -gcflags='github.com/kazzmir/opus-go/...=-d=checkptr=0' ./internal/voice
