package world

import "testing"

func TestUndoNHandlesInverseDependingOnEarlierDirectoryInverse(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	mkdirPair, err := applyOpPair(w, Op{Kind: KindMkdir, Path: "d"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("mkdir d", "", "g1", 1, []Pair{mkdirPair}); err != nil {
		t.Fatal(err)
	}
	rmdirPair, err := applyOpPair(w, Op{Kind: KindRmdir, Path: "d"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rmdir d", "", "g1", 2, []Pair{rmdirPair}); err != nil {
		t.Fatal(err)
	}

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("the directory undo depending on the previous inverse was wrongly rejected: %v", err)
	}
	if ok, err := w.IsDir("d"); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("d should not exist after undo")
	}
}
