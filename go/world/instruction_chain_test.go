package world

import "testing"

func TestChainAppendAndUndo(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("old\n")); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("new\n")}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatal(err)
	}
	record, err := chain.Append("echo new > a.txt", []Pair{{Forward: op, Inverse: inverse}})
	if err != nil {
		t.Fatal(err)
	}
	if record.Seq != 1 {
		t.Fatalf("seq = %d", record.Seq)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "old\n" {
		t.Fatalf("after undo: %q", got)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("chain has %d records, want 2", len(records))
	}
}
