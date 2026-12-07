#!/usr/bin/env bash
set -euo pipefail

printf '# Third-party licenses\n\n'
printf 'This file is generated from the Go module cache at release time.\n'
printf 'MORSE itself is GPL-3.0; each section below is the upstream license text.\n'

go mod download

while IFS= read -r dir; do
  [ -n "$dir" ] || continue
  while IFS= read -r -d '' file; do
    printf '\n===== %s =====\n\n' "$file"
    cat "$file"
    printf '\n'
  done < <(find "$dir" -maxdepth 1 -type f \( -iname 'LICENSE*' -o -iname 'COPYING*' -o -iname 'NOTICE*' \) -print0)
done < <(go list -m -f '{{if .Dir}}{{.Dir}}{{end}}' all)
