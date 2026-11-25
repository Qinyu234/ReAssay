package world

import "testing"

func TestUndoRefusesAtEffect(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}

	writePair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("after\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("write a.txt", []Pair{writePair}); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatalf("undo the recorded write: %v", err)
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("the recorded write should have been undone")
	}

	effectPair, err := EffectPair(Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("git commit -m two", []Pair{effectPair}); err != nil {
		t.Fatal(err)
	}
	headBefore, err := chain.Head()
	if err != nil {
		t.Fatal(err)
	}
	_, err = chain.UndoN(w, 1)
	if err == nil {
		t.Fatal("undo unexpectedly succeeded on an effect record")
	}
	requireIrreversibleEffect(t, err, "head-old", "git -C . reset --hard head-old", "no byte-level inverse")
	headAfter, err := chain.Head()
	if err != nil {
		t.Fatal(err)
	}
	if headAfter != headBefore {
		t.Fatalf("a failed undo still appended to the chain: %d -> %d", headBefore, headAfter)
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("undoing the effect record changed the world: a.txt reappeared")
	}
}
