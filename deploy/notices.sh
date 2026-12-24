#!/usr/bin/env bash
set -euo pipefail
printf 'Go runtime and standard library\n\n'
cat "$(go env GOROOT)/LICENSE"
go list -tags nodynamic -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/imageflow | sort -u | while read -r module version dir; do
  [[ -n "$module" ]] || continue
  test -f "$dir/LICENSE"
  for item in "$dir"/LICENSE* "$dir"/NOTICE "$dir"/lib/LICENSE.libwebp; do
    [[ -f "$item" ]] || continue
    printf '\n\n%s %s (%s)\n\n' "$module" "$version" "${item##*/}"
    cat "$item"
  done
done
