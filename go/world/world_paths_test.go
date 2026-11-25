package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRejectsParentAndDotPaths(t *testing.T) {
	w := tempWorld(t)
	for _, name := range []string{"../escape.txt", ".hidden", "a/.hidden", "/abs.txt", "C:/x.txt", "a/../../x"} {
		if err := w.WriteBytes(name, []byte("x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
}

func TestRejectsReservedAndStreamNames(t *testing.T) {
	w := tempWorld(t)
	for _, name := range []string{"CON", "con.txt", "COM1.log", "LPT9", "NUL", "aux:stream", "tail.", "tail "} {
		if err := w.WriteBytes(name, []byte("x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
}

func TestReadDoesNotCreateMissingParents(t *testing.T) {
	w := tempWorld(t)
	ok, err := w.ExistsFile("missing/deep.txt")
	if err != nil || ok {
		t.Fatalf("ExistsFile = %v, %v", ok, err)
	}
	if _, err := w.Read("missing/deep.txt"); err == nil {
		t.Fatal("read of missing file succeeded")
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read created parent dir: %v", err)
	}
}

func TestResolveMissingParentReportsNotExist(t *testing.T) {
	w := tempWorld(t)
	if _, err := w.resolve("a/b.txt", false); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("resolve = %v, want fs.ErrNotExist", err)
	}
	if _, err := w.resolve("a", false); err != nil {
		t.Fatalf("the last component should not error: %v", err)
	}
}
