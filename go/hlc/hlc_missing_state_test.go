package hlc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.json")
	c, err := New("node-x", path)
	if err != nil {
		t.Fatalf("New on a missing file should not fail: %v", err)
	}
	if got := c.Last(); got != (Stamp{}) {
		t.Fatalf("empty clock Last() = %v, want zero value", got)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("New must not create the state file; Stat returned %v", err)
	}
}
