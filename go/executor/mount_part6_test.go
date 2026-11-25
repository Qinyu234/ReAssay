package executor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenUsesStateDirectory(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(Config{Root: root}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".reassay")); err != nil {
		t.Fatalf("state directory was not created: %v", err)
	}
}
