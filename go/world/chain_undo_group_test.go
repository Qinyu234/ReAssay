package world

import "testing"

func TestUndoGroupAtTail(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	appendWrite(t, w, chain, "c.txt", "c", "g2")

	count, err := chain.UndoGroup(w, "g2")
	if err != nil {
		t.Fatalf("UndoGroup g2: %v", err)
	}
	if count != 1 {
		t.Fatalf("undo g2 count = %d", count)
	}
	if exists, _ := w.ExistsFile("c.txt"); exists {
		t.Fatal("the g2 file should be gone")
	}
	if exists, _ := w.ExistsFile("a.txt"); !exists {
		t.Fatal("the g1 file should be untouched")
	}

	appendWrite(t, w, chain, "c.txt", "c2", "g3")
	appendWrite(t, w, chain, "d.txt", "d", "g3")
	count, err = chain.UndoGroup(w, "g3")
	if err != nil {
		t.Fatalf("UndoGroup g3: %v", err)
	}
	if count != 2 {
		t.Fatalf("undo g3 count = %d", count)
	}
	for _, path := range []string{"c.txt", "d.txt"} {
		if exists, _ := w.ExistsFile(path); exists {
			t.Fatalf("%s should be gone", path)
		}
	}
	if exists, _ := w.ExistsFile("a.txt"); !exists {
		t.Fatal("the g1 file should be untouched")
	}
}
