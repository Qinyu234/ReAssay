#!/usr/bin/env bash
# Optional desktop target: Wails v3 (Go) shell around the Go + htmx server.
#
# The main deliverable in go/ stays pure standard library and builds with
# GOPROXY=off. Only this desktop target needs the Wails module, so it lives in
# its own Go module and uses a module proxy (goproxy.cn by default because
# proxy.golang.org is not reachable from this machine).
#
# Requires: Go 1.26+, WebView2 Runtime (preinstalled on Windows 11),
# no CGO and no Node/npm on Windows.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd -W 2>/dev/null || pwd)"

GO="$ROOT/.tools/go/bin/go.exe"
if [ ! -x "$GO" ]; then
  GO="$(command -v go || true)"
fi
if [ -z "$GO" ]; then
  echo "no Go toolchain: install Go 1.26+, or unpack it into .tools/go" >&2
  exit 2
fi

export GOCACHE="$ROOT/.tools/gocache" \
       GOPATH="$ROOT/.tools/gopath" \
       GOTMPDIR="$ROOT/.tools/gotmp" \
       TMP="$ROOT/.tools/gotmp" \
       TEMP="$ROOT/.tools/gotmp" \
       GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" \
       CGO_ENABLED=0 GOFLAGS=-buildvcs=false
mkdir -p "$GOCACHE" "$GOPATH" "$GOTMPDIR"

echo "== 1/3 server binary (pure standard library) =="
bash "$ROOT/go/build.sh"

echo "== 2/3 resolve Wails module =="
cd "$ROOT/desktop/wails"
"$GO" mod tidy

echo "== 3/3 build desktop shell =="
"$GO" build -buildvcs=false -ldflags="-H=windowsgui" \
  -o "$ROOT/desktop/reassay-desktop.exe" .
ls -lh "$ROOT/desktop/reassay-desktop.exe"
echo "built $ROOT/desktop/reassay-desktop.exe"
