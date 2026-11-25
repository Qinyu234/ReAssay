package world

import (
	"errors"
	"testing"
)

func TestMvRefusesExistingTarget(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("b.txt", []byte("b")); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("a.txt", "b.txt"); !errors.Is(err, ErrRenameTargetExists) {
		t.Fatalf("mv onto existing target = %v, want ErrRenameTargetExists", err)
	}
}

func TestMvRefusesDirectoryTarget(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := w.CreateDir("d"); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("a.txt", "d"); !errors.Is(err, ErrRenameTargetExists) {
		t.Fatalf("mv onto directory = %v, want ErrRenameTargetExists", err)
	}
	if got, err := w.Read("a.txt"); err != nil || got != "a" {
		t.Fatalf("source after failed mv = %q, %v", got, err)
	}
}
