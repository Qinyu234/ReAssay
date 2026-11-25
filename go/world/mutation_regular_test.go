package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckRegularRejectsNonRegular(t *testing.T) {
	dir := t.TempDir()
	if err := checkRegular(dir); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("checkRegular(directory) = %v, want ErrNotRegular", err)
	}

	regular := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(regular, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkRegular(regular); err != nil {
		t.Fatalf("checkRegular(regular file) = %v, want nil", err)
	}

	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(regular, link); err != nil {
		t.Skipf("cannot create a symlink; skipping the symlink case: %v", err)
	}
	if err := checkRegular(link); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("checkRegular(symlink) = %v, want ErrNotRegular", err)
	}
}
