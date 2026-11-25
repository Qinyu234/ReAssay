package world

import (
	"bytes"
	"testing"
)

func TestMergeExternalRenameIsOneMvPair(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("old.txt", []byte("content\n")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("old.txt", "new.txt"); err != nil {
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
	if len(pairs) != 1 {
		t.Fatalf("pairs = %d, want 1", len(pairs))
	}
	forward, inverse := pairs[0].Forward, pairs[0].Inverse
	if forward.Kind != KindMv || forward.Src != "old.txt" || forward.Dst != "new.txt" {
		t.Fatalf("forward = %+v", forward)
	}
	if inverse.Kind != KindMv || inverse.Src != "new.txt" || inverse.Dst != "old.txt" {
		t.Fatalf("inverse = %+v", inverse)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err := w.ReadBytes("old.txt")
	if err != nil {
		t.Fatalf("old.txt is missing after undo: %v", err)
	}
	if string(got) != "content\n" {
		t.Fatalf("content after undo = %q", got)
	}
	if exists, err := w.ExistsFile("new.txt"); err != nil || exists {
		t.Fatalf("new.txt is still present after undo: %v, %v", exists, err)
	}
}
