#!/usr/bin/env bash
# Compile the desktop gallery for the browser with the matching Go runtime.
set -euo pipefail
cd "$(dirname "$0")/.."

out=dist/web
mkdir -p "$out"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -mod=readonly -trimpath \
  -tags=mygo_noinspector,mygo_nodownload \
  -ldflags="-s -w -X github.com/egoist/mygo.production=1" \
  -o "$tmp/gallery.wasm" ./cmd/gallery

goroot="$(go env GOROOT)"
runtime="$goroot/lib/wasm/wasm_exec.js"
# A new toolchain or gallery must invalidate both cached files together.
digest="$(cat "$runtime" "$tmp/gallery.wasm" | shasum -a 256 | cut -c1-12)"
cp "$runtime" "$out/wasm_exec.$digest.js"
gzip -n -9 -c "$tmp/gallery.wasm" > "$out/gallery.$digest.wasm.gz"
cp web/social.png "$out/social.png"

# Keep attribution with the distributed binary, including the Go runtime.
go_license="$goroot/LICENSE"
if [[ ! -f "$go_license" ]]; then
  go_license="$goroot/../LICENSE" # Homebrew
fi
typesetting="$(go list -mod=readonly -m -f '{{.Dir}}' github.com/go-text/typesetting)"
text="$(go list -mod=readonly -m -f '{{.Dir}}' golang.org/x/text)"
{
  cat NOTICE LICENSE THIRD_PARTY_NOTICES.md
  for license in third_party/*-LICENSE fonts/OFL.txt; do
    printf '\n\n--- %s ---\n\n' "$license"
    cat "$license"
  done
  printf '\n\n--- Go runtime and wasm_exec.js ---\n\n'
  cat "$go_license"
  printf '\n\n--- go-text/typesetting and HarfBuzz ---\n\n'
  cat "$typesetting/LICENSE" "$typesetting/harfbuzz/LICENSE"
  printf '\n\n--- golang.org/x/text ---\n\n'
  cat "$text/LICENSE"
  printf '\n'
  go list -mod=readonly -m -f 'Additional Go dependency: {{.Path}} {{.Version}}' github.com/Cyenoch/mygostack
} > "$out/licenses.txt"

sed "s/@BUILD@/$digest/g" web/index.html > "$out/index.html"
