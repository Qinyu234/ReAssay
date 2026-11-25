package world

import (
	"errors"
	"testing"
)

func TestUnhideNeedsExistingParent(t *testing.T) {
	w := tempWorld(t)
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a/f", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("a/f"); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Unhide("a/f"); err == nil {
		t.Fatal("Unhide succeeded when the parent directory is missing")
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("Unhide created the parent directory a/")
	}
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Unhide("a/f"); err != nil {
		t.Fatalf("Unhide failed when the parent directory exists: %v", err)
	}
	if got, err := w.Read("a/f"); err != nil || got != "x" {
		t.Fatalf("a/f = %q, %v", got, err)
	}
}
