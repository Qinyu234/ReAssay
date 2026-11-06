#!/usr/bin/env bash
# Overnight soak: hammer the Go suite with high-count deterministic tests plus
# native fuzzing on a loop until 09:00 tomorrow, then stop.
#
# On the FIRST failure it logs the crasher and exits non-zero, so when you wake
# up you either see "ALL PASSED until ..." or exactly one failing target with its
# crash input under go/testdata/fuzz/.
#
# GOMAXPROCS is capped at 4 to stay cool (the box overheated once from a 12-worker
# mutmut run). Raise it if you want more throughput and don't mind the heat.

set -u

GO="/c/Users/Public/WorkPlace/MyAgi/.tools/go/bin/go.exe"
REPO="/c/Users/Public/WorkPlace/MyAgi"
LOG="$REPO/go/overnight_fuzz.log"
DETERMINISTIC_COUNT=60   # each Test* runs this many times per round
FUZZ_EACH="12m"          # per-target fuzz budget per round

# Go's native fuzzer writes a temp dir under $TEMP; the system Temp is denied in
# this sandbox, so redirect to a writable path inside the workspace.
export TEMP="$REPO/go/.fuzztmp"
export TMP="$TEMP"
mkdir -p "$TEMP"

cd "$REPO/go" || { echo "cannot cd to go dir"; exit 1; }

# Stop at the NEXT 09:00 — the morning you wake up, not the next calendar day.
# At 01:xx "tomorrow 9am" means today 09:00 (about 8h out), not 32h later.
NOW=$(date +%s)
TODAY9=$(date -d "09:00" +%s 2>/dev/null)
if [ -n "${TODAY9:-}" ] && [ "$NOW" -lt "$TODAY9" ]; then
  STOP=$TODAY9
else
  STOP=$(date -d "09:00 tomorrow" +%s 2>/dev/null)
  if [ -z "${STOP:-}" ]; then
    STOP=$(($(date +%s) + 8 * 3600))
  fi
fi

echo "================ OVERNIGHT SOAK START @ $(date) ================" | tee -a "$LOG"
echo "stop at epoch $STOP ($(date -d @$STOP 2>/dev/null || date -r $STOP 2>/dev/null || echo 'see epoch'))" | tee -a "$LOG"

round=0
while [ "$(date +%s)" -lt "$STOP" ]; do
  round=$((round + 1))
  echo "================ ROUND $round @ $(date) ================" | tee -a "$LOG"

  # 1) Deterministic tests, repeated many times (raises case counts massively:
  #    e.g. TestConcurrentEditsStress fires 512*4 edits, x60 rounds).
  echo "--- deterministic: go test -count=$DETERMINISTIC_COUNT ---" | tee -a "$LOG"
  GOMAXPROCS=4 "$GO" test -count="$DETERMINISTIC_COUNT" -timeout=60m ./... 2>&1 | tee -a "$LOG"
  rc=${PIPESTATUS[0]}
  if [ "$rc" -ne 0 ]; then
    echo "!!! DETERMINISTIC FAILED at round $round (rc=$rc)" | tee -a "$LOG"
    exit 1
  fi

  # 2) Fuzz rotation: native go fuzzing per target, corpus persists under
  #    testdata/fuzz/ across rounds so coverage compounds.
  for fz in FuzzSeekFrameAgreement FuzzMinimalEditLossless FuzzChangeInvert \
            FuzzStorePutGet FuzzSnapshotID FuzzGrantAuthorize FuzzPinnedInputs; do
    echo "--- fuzz $fz ($FUZZ_EACH) ---" | tee -a "$LOG"
    GOMAXPROCS=4 "$GO" test -fuzz="$fz" -fuzztime="$FUZZ_EACH" ./... 2>&1 | tee -a "$LOG"
    rc=${PIPESTATUS[0]}
    if [ "$rc" -ne 0 ]; then
      echo "!!! FUZZ FAILED: $fz at round $round" | tee -a "$LOG"
      echo "    crash input under: $REPO/go/testdata/fuzz/$fz/" | tee -a "$LOG"
      exit 1
    fi
  done

  echo "--- round $round passed ---" | tee -a "$LOG"
done

echo "================ ALL PASSED until $(date) ================" | tee -a "$LOG"
