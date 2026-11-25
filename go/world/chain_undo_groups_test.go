package world

import "testing"

func TestUndoRecordsGetDistinctGroupsAndEmptyGroupIsRefused(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")

	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatal(err)
	}

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 {
		t.Fatalf("chain should have 4 records, has %d", len(records))
	}
	first, second := records[2], records[3]
	if first.Kind != KindUndo || second.Kind != KindUndo {
		t.Fatalf("the last two records should both be undo records: %q, %q", first.Kind, second.Kind)
	}
	if first.Group == "" || second.Group == "" {
		t.Fatalf("undo records landed in an empty group: %q, %q", first.Group, second.Group)
	}
	if first.Group == second.Group {
		t.Fatalf("two undos share group %q", first.Group)
	}

	if count, err := chain.UndoGroup(w, ""); err == nil {
		t.Fatalf("UndoGroup(\"\") undid %d records, treating undo records as a group", count)
	}
	after, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(records) {
		t.Fatalf("a rejected UndoGroup changed the chain: %d records → %d records", len(records), len(after))
	}
}
