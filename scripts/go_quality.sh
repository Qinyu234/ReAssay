#!/usr/bin/env bash
# Go quality: contract tests + fuzz + mutation + cyclomatic complexity (CC).
#
# Read-only with respect to the working tree. Mutation happens in a throwaway
# copy under .tools/mutwork, because the main code is being written in parallel
# by another agent and must never be touched here.
#
# Usage: bash scripts/go_quality.sh [fuzztime-per-target, default 2s]

set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -W 2>/dev/null || pwd)"
GO="$ROOT/.tools/go/bin/go.exe"
PY="$ROOT/.venv/Scripts/python.exe"
if [ ! -x "$PY" ]; then
  PY="$(command -v python || command -v python3)"
fi
FUZZTIME="${1:-2s}"

if [ ! -x "$GO" ]; then
  echo "missing local Go toolchain: $GO" >&2
  exit 2
fi
if [ -z "$PY" ]; then
  echo "missing python for the mutation sandbox" >&2
  exit 2
fi

export GOCACHE="$ROOT/.tools/gocache" \
       GOPATH="$ROOT/.tools/gopath" \
       GOTMPDIR="$ROOT/.tools/gotmp" \
       TMP="$ROOT/.tools/gotmp" \
       TEMP="$ROOT/.tools/gotmp" \
       GOPROXY=off CGO_ENABLED=0 GOFLAGS=-buildvcs=false
mkdir -p "$GOCACHE" "$GOPATH" "$GOTMPDIR"

echo "== 1/4 contract tests =="
(cd "$ROOT/go" && "$GO" test ./...)

echo "== 2/4 fuzz (${FUZZTIME} per target) =="
for target in FuzzStorePutGet FuzzParseMode FuzzSnapshotID FuzzGrantAuthorize FuzzPinnedInputs; do
  if output="$(cd "$ROOT/go" && "$GO" test -run='^$' -fuzz="^${target}$" -fuzztime="$FUZZTIME" ./... 2>&1)"; then
    echo "  ok    $target"
  else
    echo "  FAIL  $target" >&2
    echo "$output" | tail -20 >&2
    exit 1
  fi
done

echo "== 3/4 mutation (sandbox copy, working tree untouched) =="
ROOT="$ROOT" GO="$GO" "$PY" - <<'PY'
import os, pathlib, shutil, subprocess, sys

root = pathlib.Path(os.environ["ROOT"])
src = root / "go"
work = root / ".tools" / "mutwork"
go = os.environ["GO"]
env = dict(os.environ)

if work.exists():
    shutil.rmtree(work)
shutil.copytree(src, work, ignore=shutil.ignore_patterns("*.exe", "*.out"))

# Each mutant flips one decision that a contract test is supposed to pin.
mutants = [
    ("kernel.go",   'if m == ModeReplay {',                         'if m != ModeReplay {',                         "replay must pin inputs"),
    ("kernel.go",   'if g.IssuedAt > checkpointAt {',               'if g.IssuedAt < checkpointAt {',               "grant causality must not invert"),
    ("kernel.go",   'if g.IssuedBy == "" {',                        'if g.IssuedBy != "" {',                        "a new implementation needs an approver"),
    ("store.go",    'if format.FormatVersion != FormatVersion {',   'if format.FormatVersion == FormatVersion {',   "format mismatch must be refused"),
    ("store.go",    'if got := hex.EncodeToString(sum[:]); got != id {', 'if got := hex.EncodeToString(sum[:]); got == id {', "tampered objects are not evidence"),
    ("backtest.go", 'if c.Claim != ClaimAttribution {',             'if c.Claim == ClaimAttribution {',             "only attribution is a valid claim"),
    ("backtest.go", 'if want := b.Mode.Origin(); b.Inputs.Origin != want {', 'if want := b.Mode.Origin(); b.Inputs.Origin == want {', "F4 input origin must not mix"),
    ("backtest.go", 'if b.Baseline.Name() == b.Variant.Name() {',  'if b.Baseline.Name() != b.Variant.Name() {',  "exactly one variable must be swapped"),
    ("backtest.go", 'if len(report.Divergences) > 0 {',            'if len(report.Divergences) > 999 {',          "F8 drift must refuse to conclude"),
    # Stage 3 (Brief): read-only browser + honest stubs. Each flip must be caught
    # by the Brief HTTP contracts added alongside the face.
    ("brief.go",    'if frame < 0 || frame >= total || path == "" {', 'if frame < 0 || frame >= total || path != "" {', "missing/empty path guard must stay"),
    ("brief.go",    'No such path <code>%s</code> in frame %s (404)', 'No such path <code>%s</code> in frame %s (200)', "missing path must keep its 404 copy"),
    ("brief.go",    'if _, ok := s.Journal.Snapshot(id); !ok {',    'if _, ok := s.Journal.Snapshot(id); ok {',      "unknown frame must be refused"),
    ("brief.go",    '"error": "no_such_path"',                     '"error": "ok_path"',                          "unknown path must be refused"),
]

killed = survived = skipped = 0
for filename, old, new, label in mutants:
    path = work / filename
    original = path.read_text(encoding="utf-8")
    if old not in original:
        print(f"  SKIP       {label} (main code changed; pattern gone)")
        skipped += 1
        continue
    path.write_text(original.replace(old, new, 1), encoding="utf-8")
    result = subprocess.run([go, "test", "./..."], cwd=str(work), env=env,
                            capture_output=True, text=True)
    if result.returncode != 0:
        print(f"  KILLED     {label}")
        killed += 1
    else:
        print(f"  SURVIVED   {label}  <-- contract tests have a blind spot")
        survived += 1
    path.write_text(original, encoding="utf-8")

shutil.rmtree(work, ignore_errors=True)
print(f"\n  killed={killed} survived={survived} skipped={skipped}")
if survived:
    sys.exit(1)
PY

echo "== 4/4 cyclomatic complexity (McCabe CC) =="
sources=()
for f in "$ROOT"/go/*.go; do
  case "$f" in *_test.go) continue ;; esac
  sources+=("go/$(basename "$f")")
done
(cd "$ROOT" && "$GO" build -buildvcs=false -o .tools/cc.exe scripts/cc.go && ./.tools/cc.exe "${sources[@]}")
