package hlc

import (
	"math"
	"testing"
)

func wallSequence(a, b, c int64) [6]int64 {
	return [6]int64{a, b, c, a, b, c}
}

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

		if got.WallMs < wall {
			t.Fatalf("served wall %d is behind physical %d", got.WallMs, wall)
		}
		prev = got
	}
	return c.Last()
}

func FuzzRecv(f *testing.F) {
	f.Add(int64(0), uint32(0), int64(0))
	f.Add(int64(100), uint32(5), int64(200))
	f.Add(int64(200), uint32(0), int64(100))
	f.Add(int64(math.MaxInt64), uint32(math.MaxUint32), int64(math.MaxInt64))
	f.Add(int64(1), uint32(math.MaxUint32), int64(1))

	f.Fuzz(func(t *testing.T, remoteWall int64, remoteCtr uint32, localWall int64) {
		c := mustOpen(t, NewMemoryStore(Timestamp{}))

		prev := mustNow(t, c, baselineWall(localWall))

		remote := Timestamp{WallMs: remoteWall, Counter: remoteCtr}
		got := mustRecv(t, c, remote, localWall)
		assertMergeDominates(t, remote, localWall, prev, got)

		next := mustRecv(t, c, remote, localWall)
		if next.Compare(got) < 0 {
			t.Fatalf("second Recv %v regressed below %v", next, got)
		}
		if next.Compare(remote) < 0 {
			t.Fatalf("second Recv %v behind remote %v", next, remote)
		}
	})
}

func baselineWall(localWall int64) int64 {
	if localWall > 0 {
		return localWall / 2
	}
	return localWall
}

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

		if wall >= 0 && out.Compare(in) != 0 {
			t.Fatalf("decoded value does not compare equal: %v vs %v", out, in)
		}
	})
}
