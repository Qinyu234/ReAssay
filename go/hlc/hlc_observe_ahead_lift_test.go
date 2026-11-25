package hlc

import (
	"errors"
	"testing"
)

type reassayLit588ef888Capture struct {
	v0 int64
	v1 int64
}

func (__liftctx *reassayLit588ef888Capture) reassayLit588ef888(t *testing.T) {
	c := newClockAt(t, "node-local", __liftctx.v0)
	remote := Stamp{Wall: __liftctx.v0 + __liftctx.v1, Counter: 3, Node: "node-remote"}
	got, err := c.Observe(remote)
	if err != nil {
		t.Fatalf("a stamp exactly at the bound should not fail: %v", err)
	}
	if got.Wall != remote.Wall || got.Counter != remote.Counter+1 {
		t.Fatalf("Observe = %v, want Wall=%d Counter=%d", got, remote.Wall, remote.Counter+1)
	}
}

type reassayLitdb709690Capture struct {
	v0 int64
	v1 int64
}

func (__liftctx *reassayLitdb709690Capture) reassayLitdb709690(t *testing.T) {
	c := newClockAt(t, "node-local", __liftctx.v0)
	before := c.Now()
	remote := Stamp{Wall: __liftctx.v0 + __liftctx.v1 + 60_000, Counter: 3, Node: "node-remote"}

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
		t.Fatalf("after rejection the local stamp %v must not catch up with th"+"e rejected remote %v", after, remote)
	}
}
