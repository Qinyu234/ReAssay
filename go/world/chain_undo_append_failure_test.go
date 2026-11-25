package world

import (
	"errors"
	"testing"
)

func TestUndoRollsBackWorldWhenAppendFails(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "old", "g1")
	chain.appendFailure = errors.New("disk full")

	if _, err := chain.UndoN(w, 1); err == nil {
		t.Fatal("the chain append failed but the undo reported success")
	}
	content, err := w.Read("a.txt")
	if err != nil {
		t.Fatalf("a.txt is gone after rollback: %v", err)
	}
	if content != "old" {
		t.Fatalf("a.txt after rollback = %q, want old", content)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("chain has %d records, want only the original 1", len(records))
	}
	assertNoPending(t, chain)
}
