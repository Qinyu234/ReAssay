package world

import (
	"testing"

	"reassay/hlc"
)

func TestHLCCounterBoundaryCarriesIntoWall(t *testing.T) {
	const (
		wall        = int64(9_000_000_000_000)
		lastCounter = uint32(4_294_967_294)
		maxUint32   = uint32(4_294_967_295)
		node        = "node-boundary"
	)
	c := boundaryClock(t, node, wall, lastCounter)
	if got := c.Last(); got.Wall != wall || got.Counter != lastCounter {
		t.Fatalf("loaded state = %v, want Wall=%d Counter=%d", got, wall, lastCounter)
	}

	first := c.Now()
	if first.Wall != wall || first.Counter != maxUint32 {
		t.Fatalf("first stamp after counter=2^32-2 = %v, want Wall=%d Counter="+"%d (must not carry early)",
			first, wall, maxUint32)
	}
	if len(first.String()) != 13+1+10+1+len(node) {
		t.Fatalf("encoded width was broken: %q", first.String())
	}

	second := c.Now()
	if second.Wall != wall+1 || second.Counter != 0 {
		t.Fatalf("next stamp after counter reaches 2^32-1 = %v, want Wall=%d C"+"ounter=0 (carry into Wall)", second, wall+1)
	}
	if hlc.Compare(second, first) <= 0 {
		t.Fatalf("not strictly increasing after the carry: first=%v second=%v", first, second)
	}
	if len(second.String()) != 13+1+10+1+len(node) {
		t.Fatalf("encoded width was broken after the carry: %q", second.String())
	}
	if got := c.Last(); got != second {
		t.Fatalf("Last() = %v, want the second stamp %v", got, second)
	}

	if second.Wall < 0 {
		t.Fatalf("Wall overflowed negative after the carry: %d", second.Wall)
	}
}
