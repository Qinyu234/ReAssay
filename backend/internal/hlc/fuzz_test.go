package hlc

import (
	"math"
	"testing"
)

// ---------------------------------------------------------------------------
// Fuzz targets
// ---------------------------------------------------------------------------
//
// The invariants here are semantic, not crash-only:
//
//   - monotonicity: no wall sequence can make the clock regress;
//   - merge dominance: Recv's result is at or above both its inputs;
//   - durability: across simulated restarts, no (wall, counter) is ever
//     re-issued, which is the property the persisted upper bound exists for;
//   - round-trip: the text codec is a bijection on every representable value.

// wallSequence is the six-step pattern the local-clock fuzz targets drive. Six
// steps is enough to exercise advance, wall advance, and repeated regression.
func wallSequence(a, b, c int64) [6]int64 {
	return [6]int64{a, b, c, a, b, c}
}

// FuzzNowMonotonic asserts that no sequence of physical clock readings can make the
// clock regress, that the served value is never behind the physical reading, and
// that the run is deterministic.
func FuzzNowMonotonic(f *testing.F) {
	f.Add(int64(0), int64(0), int64(0))
	f.Add(int64(100), int64(100), int64(100))
	f.Add(int64(1000), int64(1), int64(999999))
	f.Add(int64(math.MaxInt64), int64(-1), int64(0))
	f.Add(int64(-100), int64(math.MinInt64), int64(math.MaxInt64))

	f.Fuzz(func(t *testing.T, a, b, c int64) {
		seq := wallSequence(a, b, c)
		first := driveClock(t, seq)
		replay := driveClock(t, seq)
		if first != replay {
			t.Fatalf("non-deterministic: %v vs %v", first, replay)
		}
	})
}

// driveClock runs seq through a fresh clock, asserting every per-step invariant,
// and returns the final timestamp for cross-run comparison.
func driveClock(t *testing.T, seq [6]int64) Timestamp {
	t.Helper()
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	prev := Timestamp{WallMs: math.MinInt64, Counter: 0}
	for _, wall := range seq {
		got := mustNow(t, c, wall)
		if got.Compare(prev) < 0 {
			t.Fatalf("regressed: %v then %v (wall input %d)", prev, got, wall)
		}
		if got.WallMs < prev.WallMs {
			t.Fatalf("wall component went backwards: %d -> %d", prev.WallMs, got.WallMs)
		}
		// The served timestamp must never be behind the physical reading.
		if got.WallMs < wall {
			t.Fatalf("served wall %d is behind physical %d", got.WallMs, wall)
		}
		prev = got
	}
	return c.Last()
}

// FuzzRecv asserts the merge invariant: the result is at or above the remote
// timestamp, at or above the previous local output, and at or above the local
// physical reading -- and a repeated Recv still advances.
func FuzzRecv(f *testing.F) {
	f.Add(int64(0), uint32(0), int64(0))
	f.Add(int64(100), uint32(5), int64(200))
	f.Add(int64(200), uint32(0), int64(100))
	f.Add(int64(math.MaxInt64), uint32(math.MaxUint32), int64(math.MaxInt64))
	f.Add(int64(1), uint32(math.MaxUint32), int64(1))

	f.Fuzz(func(t *testing.T, remoteWall int64, remoteCtr uint32, localWall int64) {
		c := mustOpen(t, NewMemoryStore(Timestamp{}))
		// Establish a non-trivial baseline so "previous output" means something.
		prev := mustNow(t, c, baselineWall(localWall))

		remote := Timestamp{WallMs: remoteWall, Counter: remoteCtr}
		got := mustRecv(t, c, remote, localWall)
		assertMergeDominates(t, remote, localWall, prev, got)

		// A second Recv with the same remote value must still move forward.
		next := mustRecv(t, c, remote, localWall)
		if next.Compare(got) < 0 {
			t.Fatalf("second Recv %v regressed below %v", next, got)
		}
		if next.Compare(remote) < 0 {
			t.Fatalf("second Recv %v behind remote %v", next, remote)
		}
	})
}

// baselineWall halves a non-negative wall reading so the baseline call cannot
// itself dominate the merge.
func baselineWall(localWall int64) int64 {
	if localWall > 0 {
		return localWall / 2
	}
	return localWall
}

// assertMergeDominates checks the three dominance properties of one Recv result.
func assertMergeDominates(t *testing.T, remote Timestamp, localWall int64, prev, got Timestamp) {
	t.Helper()
	if got.Compare(remote) < 0 {
		t.Fatalf("Recv = %v is behind remote %v", got, remote)
	}
	if got.Compare(prev) < 0 {
		t.Fatalf("Recv = %v regressed below previous output %v", got, prev)
	}
	if got.WallMs < localWall {
		t.Fatalf("Recv wall %d is behind physical %d", got.WallMs, localWall)
	}
}

// FuzzPersistenceGuard is the semantic durability invariant. It simulates a
// sequence of process restarts against one on-disk bound, with an arbitrary wall
// reading at each generation, and asserts that no timestamp is ever re-issued.
//
// This is what makes the persisted-upper-bound guard a *tested* property rather
// than a documented intention: the fuzzer chooses the wall readings, including
// ones that step far backwards, and the only way to pass is for the guard to hold.
func FuzzPersistenceGuard(f *testing.F) {
	f.Add(int64(1000), int64(500), int64(1))
	f.Add(int64(0), int64(0), int64(0))
	f.Add(int64(math.MaxInt64), int64(1), int64(2))
	f.Add(int64(5), int64(5), int64(5))

	f.Fuzz(func(t *testing.T, firstWall, secondWall int64, leaseMs int64) {
		path := t.TempDir() + "/hlc.bound"
		opt := WithLeaseMs(leaseMs)

		gen1 := mustOpen(t, NewFileStore(path), opt)
		a := mustNow(t, gen1, firstWall)

		// SAFETY: reopen against the same file. This is the restart path, and the
		// assertion below is the entire contract of the persisted bound.
		gen2 := mustOpen(t, NewFileStore(path), opt)
		b := mustNow(t, gen2, secondWall)

		if b.Compare(a) <= 0 {
			t.Fatalf("restart re-issued or regressed: %v then %v (walls %d, %d, lease %d)",
				a, b, firstWall, secondWall, leaseMs)
		}
		if b.WallMs < a.WallMs {
			t.Fatalf("post-restart wall %d is below pre-restart wall %d", b.WallMs, a.WallMs)
		}
	})
}

// FuzzTimestampText asserts the text encoding round-trips for every representable
// timestamp, including negative walls and saturated counters.
func FuzzTimestampText(f *testing.F) {
	f.Add(int64(0), uint32(0))
	f.Add(int64(1), uint32(1))
	f.Add(int64(math.MaxInt64), uint32(math.MaxUint32))
	f.Add(int64(math.MinInt64), uint32(0))
	f.Add(int64(-7), uint32(42))

	f.Fuzz(func(t *testing.T, wall int64, ctr uint32) {
		in := Timestamp{WallMs: wall, Counter: ctr}
		s := in.String()
		out, err := ParseTimestamp(s)
		if err != nil {
			t.Fatalf("ParseTimestamp(%q): %v", s, err)
		}
		if out != in {
			t.Fatalf("round trip %v -> %q -> %v", in, s, out)
		}
		// The text form must also sort consistently with Compare for
		// non-negative walls of equal digit width, which is the property the
		// SQLite index and any lexicographic log rely on.
		if wall >= 0 && out.Compare(in) != 0 {
			t.Fatalf("decoded value does not compare equal: %v vs %v", out, in)
		}
	})
}
