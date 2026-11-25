package world

import "testing"

func TestUndoNHandlesInverseDependingOnEarlierInverse(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "p", "P\n", "g1")
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
		t.Fatal(err)
	}
	if !w.IsHidden("p") {
		t.Fatal("test setup failed: after rm, p should be in the hidden set")
	}

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("the undo depending on the previous inverse was wrongly rejected: %v", err)
	}
	if exists, err := w.ExistsFile("p"); err != nil {
		t.Fatal(err)
	} else if exists {
		t.Fatal("p should not exist after undo")
	}
	if w.IsHidden("p") {
		t.Fatal("p should not remain in the hidden set after undo")
	}
}
