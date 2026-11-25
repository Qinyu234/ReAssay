package hlc

import (
	"testing"
	"time"
)

func TestNowPhysicalClockBackward(t *testing.T) {
	c := newClockAt(t, "node-b", 5000)
	a := c.Now()

	c.now = func() time.Time { return time.UnixMilli(4000) }
	b := c.Now()

	c.now = func() time.Time { return time.UnixMilli(1) }
	d := c.Now()

	mustGreater(t, b, a, "after physical time moved back from 5000 to 4000")
	mustGreater(t, d, b, "after physical time moved back from 4000 to 1")
	for _, got := range []Stamp{b, d} {
		if got.Wall != 5000 {
			t.Fatalf("Wall should keep the high-water mark 5000, actual %d (%v)", got.Wall, got)
		}
	}
	if b.Counter != 1 || d.Counter != 2 {
		t.Fatalf("Counter should keep increasing during the rollback, actual b=%d d=%d", b.Counter, d.Counter)
	}
}
