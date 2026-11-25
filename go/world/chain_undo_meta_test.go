package world

import "testing"

func TestUndoRecordCarriesMeta(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "old", "g1")
	meta := RecordMeta{Actor: "model", TraceID: "trace-1", SpanID: "span-1"}
	if _, err := chain.UndoNMeta(w, 1, meta); err != nil {
		t.Fatal(err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	tail := records[len(records)-1]
	if tail.Kind != KindUndo {
		t.Fatalf("tail record kind = %q, want %q", tail.Kind, KindUndo)
	}
	if tail.TraceID != "trace-1" || tail.SpanID != "span-1" {
		t.Fatalf("undo record has no trace: %+v", tail)
	}
}
