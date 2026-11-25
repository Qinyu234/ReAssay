package world

import (
	"bytes"
	"testing"
)

func TestMergeExternalSpliceUndoThroughChain(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	prior := []byte("line one\nline two\n")
	if err := w.WriteBytes("code.txt", prior); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("code.txt", []byte("line 1\nline two\n")); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairs[0].Forward.Kind != KindSplice {
		t.Fatalf("pairs = %+v, want a single splice", pairs)
	}
	if _, err := chain.AppendAtom("formatter", "", "g1", 1, pairs); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.ReadBytes("code.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, prior) {
		t.Fatalf("after undo via the chain = %q, want %q", got, prior)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("chain has %d records, want 2", len(records))
	}
}
