package world

import "testing"

func TestHead(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if head, err := chain.Head(); err != nil || head != 0 {
		t.Fatalf("empty chain Head = %d, %v", head, err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	if head, err := chain.Head(); err != nil || head != 2 {
		t.Fatalf("Head = %d, %v", head, err)
	}
}

func TestTailSeesUndoKind(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := chain.Tail(); err != nil || ok {
		t.Fatalf("empty chain Tail ok = %v, %v", ok, err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	tail, ok, err := chain.Tail()
	if err != nil || !ok || tail.Seq != 1 || tail.Kind != "" {
		t.Fatalf("plain write Tail = %+v, %v, %v", tail, ok, err)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatal(err)
	}
	tail, ok, err = chain.Tail()
	if err != nil || !ok || tail.Seq != 2 || tail.Kind != KindUndo {
		t.Fatalf("post-undo Tail = %+v, %v, %v", tail, ok, err)
	}
}
