package hlc

import (
	"os"
	"path/filepath"
	"testing"
)

// ---------------------------------------------------------------------------
// Targets gremlins survivors (CONDITIONALS_BOUNDARY / NEGATION) with exact-edge
// inputs. Each test names the line it pins.
// ---------------------------------------------------------------------------

func TestRecvEqualWallDoesNotCountRegression(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 500)
	before := c.Regressions()
	got := mustRecv(t, c, ts(100, 0), 500)
	if !got.After(ts(500, 0)) {
		t.Fatalf("Recv = %v, want strictly after 500.0", got)
	}
	if c.Regressions() != before {
		t.Fatalf("Regressions = %d, want %d (equal wall is not a step back)", c.Regressions(), before)
	}
}

func TestRecvSameWallEqualRemoteCounter(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(ts(300, 4)))
	got := mustRecv(t, c, ts(300, 4), 300)
	if got != ts(300, 5) {
		t.Fatalf("Recv = %v, want 300.5 when counters tie", got)
	}
}

func TestWithLeaseMsZeroSetsExactServeBound(t *testing.T) {
	plain := mustOpen(t, NewMemoryStore(Timestamp{}))
	leased := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(0))
	gotPlain := mustNow(t, plain, 250)
	gotLeased := mustNow(t, leased, 250)
	if gotPlain != gotLeased || gotPlain != ts(250, 0) {
		t.Fatalf("plain=%v leased=%v, want both 250.0", gotPlain, gotLeased)
	}
	if plain.Bound() != gotPlain || leased.Bound() != gotLeased {
		t.Fatalf("bounds plain=%v leased=%v, want exact serve", plain.Bound(), leased.Bound())
	}
}

func TestLeaseBoundSaturatesBeforeWallOverflow(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(10))
	got := mustNow(t, c, MaxWallMs-9)
	if got.WallMs != MaxWallMs-9 {
		t.Fatalf("served %v, want wall MaxWallMs-9", got)
	}
	if c.Bound().WallMs != MaxWallMs {
		t.Fatalf("bound wall %d, want MaxWallMs (lease must not overflow int64)", c.Bound().WallMs)
	}
}

func TestParseTimestampRejectsDoubleSeparator(t *testing.T) {
	if _, err := ParseTimestamp("1..2"); err == nil {
		t.Fatal("ParseTimestamp(\"1..2\") = nil, want error (extra separator in counter)")
	}
}

func TestParseTimestampRejectsDotOnly(t *testing.T) {
	if _, err := ParseTimestamp(string(textSeparator)); err == nil {
		t.Fatal("ParseTimestamp(\".\") = nil, want error")
	}
}

func TestSyncDirIgnoresNonDirectoryPath(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if syncDir(file) {
		t.Fatal("syncDir on a file path must not claim success")
	}
}

func TestSyncDirRunsOnRegularDirectory(t *testing.T) {
	if !syncDir(t.TempDir()) {
		t.Fatal("syncDir must return true on a regular directory")
	}
}

func TestAcceptLeaseMsBoundary(t *testing.T) {
	if !acceptLeaseMs(0) {
		t.Fatal("lease 0 must be accepted")
	}
	if acceptLeaseMs(-1) {
		t.Fatal("negative lease must be rejected")
	}
}

func TestNeedPersistBoundRejectsEqualHorizon(t *testing.T) {
	h := ts(100, 5)
	if needPersistBound(h, h) {
		t.Fatal("equal timestamps must not trigger persistence")
	}
	if !needPersistBound(ts(100, 6), h) {
		t.Fatal("strictly greater timestamps must persist")
	}
}

func TestPreferHigherCounterRequiresStrictIncrease(t *testing.T) {
	if preferHigherCounter(5, 5) {
		t.Fatal("equal counters must not prefer remote")
	}
	if !preferHigherCounter(5, 6) {
		t.Fatal("greater counter must be preferred")
	}
}

func TestLeaseWallAfterAddBoundary(t *testing.T) {
	if got := leaseWallAfterAdd(100, 0); got != 100 {
		t.Fatalf("zero lease must be identity, got %d want 100", got)
	}
	if got := leaseWallAfterAdd(100, 50); got != 150 {
		t.Fatalf("in range got %d want 150", got)
	}
	if got := leaseWallAfterAdd(MaxWallMs-10, 10); got != MaxWallMs {
		t.Fatalf("at exact margin got %d want MaxWallMs", got)
	}
	if got := leaseWallAfterAdd(MaxWallMs-9, 10); got != MaxWallMs {
		t.Fatalf("overflow sum got %d want MaxWallMs", got)
	}
	if got := leaseWallAfterAdd(MaxWallMs, 0); got != MaxWallMs {
		t.Fatalf("identity at ceiling got %d want MaxWallMs", got)
	}
	if got := leaseWallAfterAdd(MaxWallMs-11, 10); got != MaxWallMs-1 {
		t.Fatalf("below margin got %d want MaxWallMs-1", got)
	}
}

func TestCounterHasSeparatorLeadingDot(t *testing.T) {
	if !counterHasSeparator(".2") {
		t.Fatal("counter with leading separator must be rejected")
	}
	if counterHasSeparator("23") {
		t.Fatal("plain counter must be accepted")
	}
}

func TestLaterWallPreferBStrict(t *testing.T) {
	if laterWallPreferB(3, 3) {
		t.Fatal("equal walls must not prefer b")
	}
	if !laterWallPreferB(3, 4) {
		t.Fatal("greater b must be preferred")
	}
}

func TestParseTimestampRejectsLeadingDotCounter(t *testing.T) {
	if _, err := ParseTimestamp(".1"); err == nil {
		t.Fatal("ParseTimestamp(\".1\") = nil, want error")
	}
}

func TestFoundTextSeparatorBoundary(t *testing.T) {
	if !foundTextSeparator(0) {
		t.Fatal("separator at index 0 must be found")
	}
	if foundTextSeparator(-1) {
		t.Fatal("missing separator must not be found")
	}
}
