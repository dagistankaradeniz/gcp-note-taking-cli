#!/usr/bin/env bash
# Builds the web terminal (the Quillink CLI for the browser) into $1:
# quillink.wasm, wasm_exec.js (Go's own loader, same Go version) and
# worker.js. The web app runs this at build time (its
# scripts/build-terminal.mjs), so the web terminal is always the CLI at
# the commit it was built from.
set -euo pipefail
out="${1:?usage: build.sh <output dir>}"
here="$(cd "$(dirname "$0")" && pwd)"
mkdir -p "$out"
cd "$here"
version="$(git -C "$here/.." describe --tags --abbrev=0 2>/dev/null || echo dev)"
version="${version#v}"
commit="$(git -C "$here/.." rev-parse --short HEAD)"
built="$(git -C "$here/.." log -1 --format=%cI)"
pkg=github.com/dagistankaradeniz/gcp-note-taking-cli/internal/client
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X $pkg.Version=$version -X $pkg.Commit=$commit -X $pkg.BuildDate=$built" \
  -o "$out/quillink.wasm" .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
cp worker.js "$out/worker.js"
