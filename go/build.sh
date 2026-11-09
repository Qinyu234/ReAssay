#!/usr/bin/env bash
# Build the distributable single binary.
#
# Prefer the repo-local toolchain (.tools/go, gitignored); fall back to a system
# Go so a fresh clone can build without unpacking anything into the repo.
# No network, no CGO, no runtime dependencies: the UI is go:embed'd.
# -buildvcs=false is required on this machine: spawning git.exe for VCS
# stamping is denied (WinError 5).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -W 2>/dev/null || pwd)"

GO="$ROOT/.tools/go/bin/go.exe"
if [ ! -x "$GO" ]; then
  GO="$(command -v go || true)"
fi
if [ -z "$GO" ]; then
  echo "no Go toolchain: install Go, or unpack it into .tools/go" >&2
  exit 2
fi

export GOCACHE="${GOCACHE:-$ROOT/.tools/gocache}" \
       GOPATH="${GOPATH:-$ROOT/.tools/gopath}" \
       GOTMPDIR="${GOTMPDIR:-$ROOT/.tools/gotmp}" \
       GOPROXY=off CGO_ENABLED=0 GOFLAGS="-buildvcs=false -mod=vendor"
mkdir -p "$GOCACHE" "$GOPATH" "$GOTMPDIR"
cd "$ROOT/go"

echo "== gate: contract tests =="
# t.TempDir() follows TMP/TEMP; the system temp is not writable on this machine,
# so point both at the managed directory created above.
TMP="$GOTMPDIR" TEMP="$GOTMPDIR" "$GO" test ./...

echo "== build =="
"$GO" build -buildvcs=false -mod=vendor -o reassay.exe .
ls -lh reassay.exe
echo "built $ROOT/go/reassay.exe"
