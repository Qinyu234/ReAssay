package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRedirectAppendRequiresReadablePreImage(t *testing.T) {
	w := tempWorld(t)
	op := Op{Kind: KindRedirectAppend, Path: "missing.txt", Content: []byte("x\n")}

	if err := op.Apply(w); err == nil {
		t.Fatal("append to a missing file succeeded; SEMANTICS 4.2 requires p to be readable and rejects a missing file")
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("append to a missing file returned err = %v, want fs.ErrNotExist", err)
	}
	if _, err := op.Inverse(w); err == nil {
		t.Fatal("computing the inverse of append for a missing file succeeded, want rejection")
	}
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(files) != 0 {
		t.Fatalf("a failed append left files in the world: %v", files)
	}
	if _, err := os.Lstat(filepath.Join(w.Root(), "missing.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a failed append left files on disk: %v", err)
	}
}
