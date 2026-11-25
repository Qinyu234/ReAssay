package world

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

func TestCheckRegularDoesNotSwallowLstatError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	err := checkRegular(missing)
	if err == nil {
		t.Fatal("checkRegular(missing path) = nil; the Lstat error was swallowed")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("checkRegular(missing path) = %v, want fs.ErrNotExist", err)
	}
}
