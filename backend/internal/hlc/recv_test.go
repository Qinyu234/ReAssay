package hlc

import (
	"fmt"
	"testing"
)

// errDuplicate reports a timestamp issued twice, which is the single invariant
// violation this package must never produce.
func errDuplicate(ts Timestamp) error {
	return fmt.Errorf("duplicate timestamp %v", ts)
}

// ---------------------------------------------------------------------------
// Recv
// ---------------------------------------------------------------------------
//
// Recv is the HLC merge step. Each case below names the branch it drives, because
// the branch structure *is* the algorithm: the three-way maximum of
// (local wall, remote wall, physical wall) determines both the wall component and
// which counter is consumed.

func TestRecvRemoteAhead(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 100)
	if got := mustRecv(t, c, ts(200, 5), 100); got != ts(200, 6) {
		t.Fatalf("got %v, want 200.6", got)
	}
}

func TestRecvSameWallTakesHigherCounter(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 300) // local 300.0
	if got := mustRecv(t, c, ts(300, 9), 300); got != ts(300, 10) {
		t.Fatalf("got %v, want 300.10", got)
	}
}

func TestRecvSameWallLocalCounterHigher(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	for i := 0; i < 5; i++ {
		mustNow(t, c, 300) // local ends at 300.4
	}
	if got := mustRecv(t, c, ts(300, 2), 300); got != ts(300, 5) {
		t.Fatalf("got %v, want 300.5 (max counter + 1)", got)
	}
}

func TestRecvLocalWallAheadOfRemote(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 900) // local 900.0
	if got := mustRecv(t, c, ts(100, 7), 900); got != ts(900, 1) {
		t.Fatalf("got %v, want 900.1", got)
	}
}

func TestRecvPhysicalClockAheadOfBoth(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 100) // local 100.0
	if got := mustRecv(t, c, ts(150, 3), 400); got != ts(400, 0) {
		t.Fatalf("got %v, want 400.0", got)
	}
}

func TestRecvRemoteBehindLocal(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 500)
	got := mustRecv(t, c, ts(10, 10), 500)
	if got.WallMs != 500 {
		t.Fatalf("wall = %d, want 500 (local wall dominates)", got.WallMs)
	}
	if !got.After(ts(500, 0)) {
		t.Fatalf("got %v, want strictly after 500.0", got)
	}
}

// TestRecvAlwaysAdvances drives every branch in sequence and requires strict
// progress at each step, with the result never behind the remote.
func TestRecvAlwaysAdvances(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	inputs := []struct {
		name   string
		remote Timestamp
		wall   int64
	}{
		{"both zero", ts(0, 0), 0},
		{"both zero again", ts(0, 0), 0},
		{"equal walls", ts(5, 5), 5},
		{"equal walls again", ts(5, 5), 5},
		{"physical ahead", ts(1, 0), 9},
		{"remote saturated", ts(9, MaxCounter), 9},
		{"everything behind", ts(1, 0), 1},
	}
	prev := Timestamp{WallMs: -1, Counter: 0}
	for _, in := range inputs {
		got := mustRecv(t, c, in.remote, in.wall)
		if !got.After(prev) {
			t.Fatalf("%s: Recv(%v,%d) = %v did not advance past %v", in.name, in.remote, in.wall, got, prev)
		}
		if got.Before(in.remote) {
			t.Fatalf("%s: Recv = %v is behind remote %v", in.name, got, in.remote)
		}
		prev = got
	}
}

func TestRecvNegativeWallIsRegression(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 1000)
	got := mustRecv(t, c, ts(10, 0), -50)
	if !got.After(ts(1000, 0)) {
		t.Fatalf("got %v, want ahead of 1000.0", got)
	}
	if c.Regressions() != 1 {
		t.Fatalf("Regressions = %d, want 1", c.Regressions())
	}
}

// TestRecvRemoteCounterOnlyWhenWallsMatch pins the subtle part of the merge: a
// remote counter must be consumed only when the two wall components are equal. A
// remote counter at a *lower* wall carries no information about how many ticks
// happened at the higher wall.
func TestRecvRemoteCounterOnlyWhenWallsMatch(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(ts(500, 2)))
	// Remote wall is lower; its huge counter must not leak into the result.
	got := mustRecv(t, c, ts(100, MaxCounter), 500)
	if got != ts(500, 3) {
		t.Fatalf("got %v, want 500.3 (remote counter must be ignored)", got)
	}

	// Remote wall is higher; its counter is consumed because the result sits at
	// that wall.
	c2 := mustOpen(t, NewMemoryStore(ts(100, 0)))
	got2 := mustRecv(t, c2, ts(900, 7), 100)
	if got2 != ts(900, 8) {
		t.Fatalf("got %v, want 900.8", got2)
	}
}
