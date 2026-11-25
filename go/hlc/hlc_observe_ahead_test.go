package hlc

import (
	"errors"
	"testing"
	"time"
)

func TestObserveRemoteAheadBound(t *testing.T) {
	const wall = int64(1_700_000_000_000)
	limit := int64(DefaultMaxRemoteAhead / time.Millisecond)

	t.Run("accepted exactly at the bound", func(t *testing.T) {
		c := newClockAt(t, "node-local", wall)
		remote := Stamp{Wall: wall + limit, Counter: 3, Node: "node-remote"}
		got, err := c.Observe(remote)
		if err != nil {
			t.Fatalf("a stamp exactly at the bound should not fail: %v", err)
		}
		if got.Wall != remote.Wall || got.Counter != remote.Counter+1 {
			t.Fatalf("Observe = %v, want Wall=%d Counter=%d", got, remote.Wall, remote.Counter+1)
		}
	})

	t.Run("clearly ahead is rejected without polluting state", func(t *testing.T) {
		c := newClockAt(t, "node-local", wall)
		before := c.Now()
		remote := Stamp{Wall: wall + limit + 60_000, Counter: 3, Node: "node-remote"}

		got, err := c.Observe(remote)
		if !errors.Is(err, ErrRemoteAhead) {
			t.Fatalf("error from observing an ahead stamp = %v, want ErrRemoteAhead", err)
		}
		if got != (Stamp{}) {
			t.Fatalf("a rejection should return the zero stamp, actual %v", got)
		}
		if c.Last() != before {
			t.Fatalf("Last() after rejection = %v, want it to stay %v", c.Last(), before)
		}

		after := c.Now()
		if after.Wall != before.Wall || after.Counter != before.Counter+1 {
			t.Fatalf("Now after rejection = %v, want Wall=%d Counter=%d", after, before.Wall, before.Counter+1)
		}
		if Compare(after, remote) >= 0 {
			t.Fatalf("after rejection the local stamp %v must not catch up with the rejected remote %v", after, remote)
		}
	})
}
