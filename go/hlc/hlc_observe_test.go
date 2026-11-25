package hlc

import "testing"

func TestObserveFuture(t *testing.T) {
	const wall = int64(1_700_000_000_000)
	c := newClockAt(t, "node-local", wall)
	before := c.Now()

	remote := Stamp{Wall: wall + 60_000, Counter: 7, Node: "node-remote"}
	got, err := c.Observe(remote)
	if err != nil {
		t.Fatalf("Observe should not fail for a future stamp within the bound: %v", err)
	}

	if got.Wall != remote.Wall {
		t.Fatalf("Wall after observing a future stamp = %d, want it to jump to %d", got.Wall, remote.Wall)
	}
	if got.Counter != remote.Counter+1 {
		t.Fatalf("Counter = %d, want remote.Counter+1 = %d", got.Counter, remote.Counter+1)
	}
	if got.Node != "node-local" {
		t.Fatalf("the stamp produced by Observe should belong to the local node, actual Node=%q", got.Node)
	}
	mustGreater(t, got, remote, "return value of Observe for a future stamp")
	mustGreater(t, got, before, "Observe for a future stamp relative to the previous local stamp")
	if c.Last() != got {
		t.Fatalf("Last() = %v, want the Observe return value %v", c.Last(), got)
	}
}

func TestObservePast(t *testing.T) {
	c := newClockAt(t, "node-local", 5000)
	before := c.Now()

	remote := Stamp{Wall: 1000, Counter: 99, Node: "node-remote"}
	got, err := c.Observe(remote)
	if err != nil {
		t.Fatalf("Observe should not fail for a past stamp: %v", err)
	}

	if got.Wall != 5000 {
		t.Fatalf("Wall after observing a past stamp = %d, must not go back from 5000", got.Wall)
	}
	if got.Counter != before.Counter+1 {
		t.Fatalf("Counter = %d, want previous local Counter+1 = %d", got.Counter, before.Counter+1)
	}
	mustGreater(t, got, before, "return value of Observe for a past stamp")
	mustGreater(t, got, remote, "Observe for a past stamp relative to remote")
}
