#!/usr/bin/env bash
# The full test procedure, in one entry point.
#
# Five stages, because they answer five different questions:
#   1 format + vet        does it even look like Go
#   2 contract tests      does any test fail
#   3 coverage            which statements never ran
#   4 fuzz                does an invariant survive arbitrary input
#   5 mutation            can the tests tell a defect from a working build
#
# The rule this project was built to: a surviving mutant is red, not a style
# opinion. Stages 1–3 are seconds, 4 is FUZZTIME per target, and 5 is one full
# suite run per mutant, so it is the only slow stage.
#
# Usage:
#   bash go/quality.sh              # all stages, 3s of fuzz per target
#   bash go/quality.sh 10s          # longer fuzz
#   SKIP_MUTATION=1 bash go/quality.sh
#   CC_ALL=1 bash go/quality.sh     # print every function's complexity
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
# go.exe needs a Windows path. cygpath exists in Git Bash and prints the mixed form
# Go accepts; WSL has no cygpath, and there the POSIX path is already right.
if command -v cygpath >/dev/null 2>&1; then
  ROOT="$(cygpath -m "$ROOT")"
fi

# Same toolchain rule as build.sh: prefer the repo-local Go, fall back to a system
# one so a fresh clone can run this without unpacking anything into the repo.
if [ -z "${GO:-}" ]; then
  if [ -x "$ROOT/.tools/go/bin/go.exe" ]; then
    GO="$ROOT/.tools/go/bin/go.exe"
  else
    GO="$(command -v go || true)"
  fi
fi
if [ -z "$GO" ]; then
  echo "no Go toolchain: install Go, or unpack it into .tools/go" >&2
  if grep -qi microsoft /proc/version 2>/dev/null; then
    echo "on Windows this is WSL; the toolchain and the paths are Windows — run it from Git Bash instead:" >&2
    echo '  "C:\Program Files\Git\bin\bash.exe" go/quality.sh' >&2
  fi
  exit 2
fi
GOFMT="${GOFMT:-}"
if [ -z "$GOFMT" ]; then
  if [ -x "$(dirname "$GO")/gofmt.exe" ]; then
    GOFMT="$(dirname "$GO")/gofmt.exe"
  else
    GOFMT="$(dirname "$GO")/gofmt"
  fi
fi
FUZZTIME="${1:-3s}"
COVER_MIN="${COVER_MIN:-85}"

# The caches live in the repo and are set unconditionally: an inherited GOCACHE
# from another shell is usually the wrong path form for this toolchain.
export GOCACHE="$ROOT/.tools/gocache"
export GOPATH="$ROOT/.tools/gopath"
export GOTMPDIR="$ROOT/.tools/gotmp"
export TMP="$GOTMPDIR" TEMP="$GOTMPDIR"
export GOPROXY="${GOPROXY:-off}" CGO_ENABLED=0 GOFLAGS="-buildvcs=false -mod=vendor"
mkdir -p "$GOCACHE" "$GOPATH" "$GOTMPDIR"

cd "$HERE"
fail() { echo "FAIL: $*" >&2; exit 1; }
sources() { ls *.go | grep -v '_test\.go$'; }

echo "== 1/5 format + vet =="
unformatted="$("$GOFMT" -l $(sources))"
[ -z "$unformatted" ] || fail "gofmt: $(echo "$unformatted" | tr '\n' ' ')"
"$GO" vet ./... || fail "vet"
echo "  ok"

echo "== 2/5 contract tests =="
"$GO" test -count=1 -timeout 10m ./... || fail "tests"

echo "== 3/5 coverage =="
"$GO" test -count=1 -coverprofile coverprofile.out -covermode atomic . >/dev/null || fail "coverage run"
total="$("$GO" tool cover -func=coverprofile.out | awk '/^total:/{print $3}' | tr -d '%')"
echo "  total ${total}%  (floor ${COVER_MIN}%)"
awk -v t="$total" -v m="$COVER_MIN" 'BEGIN{exit (t+0 < m+0)}' || fail "coverage ${total}% is below ${COVER_MIN}%"

echo "== 4/5 fuzz (${FUZZTIME} per target) =="
for target in $(grep -ho '^func Fuzz[A-Za-z0-9_]*' *_test.go | sed 's/^func //'); do
  if out="$("$GO" test -run='^$' -fuzz="^${target}$" -fuzztime="$FUZZTIME" . 2>&1)"; then
    echo "  ok    $target"
  else
    echo "$out" | tail -20 >&2
    fail "fuzz $target"
  fi
done

if [ "${SKIP_MUTATION:-0}" != "1" ]; then
  echo "== 5/5 mutation (one suite run per mutant; the slow stage) =="
  set +e
  REASSAY_MUTATE=1 "$GO" test -count=1 -run TestMutants -timeout 40m -v . 2>&1 |
    grep -E 'KILLED|SURVIVED|SKIP|killed=' 
  status="${PIPESTATUS[0]}"
  set -e
  [ "$status" -eq 0 ] || fail "a mutant survived or a pattern went stale (see above)"
fi

echo "== cyclomatic complexity (CC_ALL=1 to list every function) =="
"$GO" test -count=1 -run TestCyclomaticComplexity -v . 2>&1 | grep -E 'cc=|above CC'

echo
echo "all stages passed"
