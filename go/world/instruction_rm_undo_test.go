package world

import (
	"errors"
	"testing"
)

func TestRmUndoWithoutHiddenPreImage(t *testing.T) {
	w := tempWorld(t)
	err := Op{Kind: KindRmUndo, Path: "a.txt"}.Apply(w)
	if err == nil {
		t.Fatal("rm_undo on a visible file succeeded")
	}
	if !errors.Is(err, ErrUnverifiedRmUndo) {
		t.Fatalf("rm_undo error = %v, want ErrUnverifiedRmUndo", err)
	}
}

func TestRmUndoAfterPathRecreated(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	rm := Op{Kind: KindRm, Path: "p"}
	inverse, err := rm.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := rm.Apply(w); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("NEW\n")); err != nil {
		t.Fatal(err)
	}
	if w.IsHidden("p") {
		t.Fatal("marker still present after recreating a file with the same name")
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("undo rm: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original\n" {
		t.Fatalf("after undo = %q, want %q", got, "original\n")
	}
}
