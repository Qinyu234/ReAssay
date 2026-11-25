package world

import (
	"os"
	"testing"
)

func TestRmUndoRestoresMatchingPreImage(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRm, Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("rm a.txt", []Pair{pair}); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "original\n" {
		t.Fatalf("restored %q", got)
	}
	if err := chain.Verify(); err != nil {
		t.Fatalf("verify after undo: %v", err)
	}
}
