package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUndoNRollbackRestoresHiddenMarker(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("P\n")); err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "r", "R", "g1")
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(w.Root(), "r")); err != nil {
		t.Fatal(err)
	}

	before, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	hiddenPath := filepath.Join(w.State(), "hidden", "p")
	hiddenBefore, err := os.ReadFile(hiddenPath)
	if err != nil {
		t.Fatal(err)
	}
	if !w.IsHidden("p") {
		t.Fatal("test setup failed: p should be in the hidden set")
	}

	if _, err := chain.UndoN(w, 2); err == nil {
		t.Fatal("the second inverse is not applicable but the undo succeeded")
	}

	after, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	assertSnapshotsEqual(t, w, before, after, "the world differs after rollback from before the undo")
	if !w.IsHidden("p") {
		t.Fatal("p lost its hidden marker after rollback")
	}
	assertHiddenBytes(t, hiddenPath, hiddenBefore)
	assertNoPending(t, chain)
}
