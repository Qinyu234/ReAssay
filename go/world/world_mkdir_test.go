package world

import (
	"path/filepath"
	"testing"
)

func TestMkdirNeedsParent(t *testing.T) {
	w := tempWorld(t)
	if err := w.CreateDir("a/b"); err == nil {
		t.Fatal("mkdir without parent succeeded")
	}
	if err := w.CreateDir("a"); err != nil {
		t.Fatalf("mkdir a: %v", err)
	}
	if err := w.CreateDir("a/b"); err != nil {
		t.Fatalf("mkdir a/b: %v", err)
	}
}

func TestStateDirIsNotInTheWorld(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	files, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if filepath.ToSlash(f) == StateDir || len(f) >= len(StateDir) && f[:len(StateDir)] == StateDir {
			t.Fatalf("state dir leaked into the world: %v", files)
		}
	}
}
