package world

import (
	"strings"
	"testing"
)

func TestUndoGroupRefusesNonTail(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g2")
	if _, err := chain.UndoGroup(w, "g1"); err == nil ||
		!strings.Contains(err.Error(), "group g1 is not at the chain tail; cannot undo only it") {
		t.Fatalf("err = %v", err)
	}
	if exists, _ := w.ExistsFile("b.txt"); !exists {
		t.Fatal("the world should not change after a rejection")
	}
}
