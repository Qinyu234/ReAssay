package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUndoNLeavesEverythingUntouchedWhenLaterInverseIsNotApplicable(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "c.txt", "c", "g1")
	appendWrite(t, w, chain, "d.txt", "d", "g1")

	if err := os.Remove(filepath.Join(w.Root(), "c.txt")); err != nil {
		t.Fatal(err)
	}
	before, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	recordsBefore, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := chain.UndoN(w, 2); err == nil {
		t.Fatal("the second inverse is not applicable but the undo succeeded")
	}

	after, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	assertSnapshotsEqual(t, w, before, after, "a failed undo changed the world")
	recordsAfter, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(recordsAfter) != len(recordsBefore) {
		t.Fatalf("a failed undo appended to the chain: %d records → %d records", len(recordsBefore), len(recordsAfter))
	}
	assertNoPending(t, chain)
}
