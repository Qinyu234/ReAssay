#!/usr/bin/env bash
# Build the single-binary skeleton with the repo-local Go toolchain.
# No system install, no network, no CGO.
# -buildvcs=false is required here: spawning git.exe for VCS stamping is denied.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -W 2>/dev/null || pwd)"
mkdir -p "$ROOT/.tools/gocache" "$ROOT/.tools/gopath" "$ROOT/.tools/gotmp"
cd "$ROOT/go"
GOCACHE="$ROOT/.tools/gocache" \
GOPATH="$ROOT/.tools/gopath" \
GOTMPDIR="$ROOT/.tools/gotmp" \
GOPROXY=off CGO_ENABLED=0 \
  "$ROOT/.tools/go/bin/go.exe" build -buildvcs=false -o reassay.exe .
echo "built $ROOT/go/reassay.exe"
