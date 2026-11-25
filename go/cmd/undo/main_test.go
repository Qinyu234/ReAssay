package main

import (
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func appendWrite(t *testing.T, w *world.World, chain *world.Chain, path, content, group string) {
	t.Helper()
	op := world.Op{Kind: world.KindRedirect, Path: path, Content: []byte(content)}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse %s: %v", path, err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply %s: %v", path, err)
	}
	if _, err := chain.AppendAtom("write "+path, "", group, 1, []world.Pair{{Forward: op, Inverse: inverse}}); err != nil {
		t.Fatalf("append %s: %v", path, err)
	}
}

func TestLastGroupOnlyUndoesOneUndoRecord(t *testing.T) {
	dir := t.TempDir()
	w, err := world.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	chain, err := world.OpenChain(w.State())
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
	before, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}

	if err := run(dir, 1, false, "", true); err != nil {
		t.Fatalf("-last: %v", err)
	}

	after, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("-last should record exactly one new undo: chain %d -> %d records", len(before), len(after))
	}
	if _, err := os.Stat(filepath.Join(dir, "b.txt")); err == nil {
		t.Fatal("-last treated two undos as one group: b.txt came back")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
