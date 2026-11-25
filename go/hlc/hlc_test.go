package hlc

import (
	"testing"
	"time"
)

func newClockAt(t *testing.T, node string, ms int64) *Clock {
	t.Helper()
	c, err := New(node, "")
	if err != nil {
		t.Fatalf("New(%q, \"\") failed: %v", node, err)
	}
	c.now = func() time.Time { return time.UnixMilli(ms) }
	return c
}

func mustGreater(t *testing.T, a, b Stamp, what string) {
	t.Helper()
	if Compare(a, b) <= 0 {
		t.Fatalf("%s: expected %v > %v, actual Compare=%d", what, a, b, Compare(a, b))
	}
}

func TestNowMonotonic(t *testing.T) {
	const wall = int64(1_700_000_000_123)
	c := newClockAt(t, "node-a", wall)

	prev := c.Now()
	if _raAny(func() bool {
		return prev.Wall != wall
	}, func() bool {
		return prev.Counter != 0
	}, func() bool {
		return prev.Node != "node-a"
	}) {
		t.Fatalf("first stamp = %+v, want Wall=%d Counter=0 Node=node-a", prev, wall)
	}
	for i := 0; i < 1000; i++ {
		got := c.Now()
		if Compare(prev, got) >= 0 {
			t.Fatalf("Now call %d did not strictly increase: prev=%v now=%v", i+1, prev, got)
		}
		if got.Wall != wall {
			t.Fatalf("physical time did not move but Wall changed from %d to %d", wall, got.Wall)
		}
		if got.Counter != prev.Counter+1 {
			t.Fatalf("Counter should increase by one each time: prev=%d now=%d", prev.Counter, got.Counter)
		}
		prev = got
	}
	if prev.Counter != 1000 {
		t.Fatalf("after 1001 Now calls Counter = %d, want 1000", prev.Counter)
	}
	if c.Last() != prev {
		t.Fatalf("Last() = %v, want the last stamp %v", c.Last(), prev)
	}
}
