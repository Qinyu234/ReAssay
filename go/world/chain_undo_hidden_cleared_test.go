package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUndoNRollbackKeepsClearedHiddenMarkerCleared(t *testing.T) {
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
	writePair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "p", Content: []byte("NEW\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("write p", "", "g1", 3, []Pair{writePair}); err != nil {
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
	if w.IsHidden("p") {
		t.Fatal("test setup failed: after the rewrite, p should no longer be in the hidden set")
	}

	if _, err := chain.UndoN(w, 3); err == nil {
		t.Fatal("the third inverse is not applicable but the undo succeeded")
	}

	after, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	assertSnapshotsEqual(t, w, before, after, "the world differs after rollback from before the undo")
	if w.IsHidden("p") {
		t.Fatal("rollback invented a hidden marker for p")
	}
	assertNoHiddenFile(t, hiddenPath)
	assertNoPending(t, chain)
}
