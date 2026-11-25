package kernel

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRenameFileRejectsMissingSource(t *testing.T) {
	k := openK(t)
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "missing.txt", "b.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a missing source should return ErrNotExist, got %v", err)
	}
}

func TestRenameFileRejectsMissingParent(t *testing.T) {
	k := openK(t)
	if err := os.WriteFile(filepath.Join(k.World().Root(), "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "dir/b.txt"); !errors.Is(err, ErrNoParent) {
		t.Fatalf("a missing parent should return ErrNoParent, got %v", err)
	}
}

func TestRenameFileRejectsFileAsParent(t *testing.T) {
	k := openK(t)
	root := k.World().Root()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "blocker.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "blocker.txt/deep/b.txt"); !errors.Is(err, ErrNoParent) {
		t.Fatalf("a parent path that is not a directory should return ErrNoParent, got %v", err)
	}
}
