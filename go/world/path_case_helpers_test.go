package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func caseInsensitiveFS(t *testing.T, root string) bool {
	t.Helper()
	const probe = "ReAssayCaseProbe"
	if err := os.WriteFile(filepath.Join(root, probe), []byte("x"), 0o644); err != nil {
		t.Fatalf("write case probe: %v", err)
	}
	defer os.Remove(filepath.Join(root, probe))
	_, err := os.Lstat(filepath.Join(root, strings.ToLower(probe)))
	return err == nil
}

func exactEntry(t *testing.T, dir, name string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("readdir %s: %v", dir, err)
	}
	for _, entry := range entries {
		if entry.Name() == name {
			return true
		}
	}
	return false
}
