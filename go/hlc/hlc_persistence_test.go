package hlc

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRestartFromDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hlc.json")

	c1, err := New("node-a", path)
	if err != nil {
		t.Fatalf("initial New failed: %v", err)
	}
	c1.now = func() time.Time { return time.UnixMilli(7000) }
	before := c1.Now()
	if err := c1.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	c2, err := New("node-a", path)
	if err != nil {
		t.Fatalf("New after restart failed: %v", err)
	}
	if got := c2.Last(); got != before {
		t.Fatalf("Last() after restart = %v, want %v", got, before)
	}
	c2.now = func() time.Time { return time.UnixMilli(1) }
	after := c2.Now()
	mustGreater(t, after, before, "the first Now after restart")
	if after.Wall != before.Wall || after.Counter != before.Counter+1 {
		t.Fatalf("first stamp after restart = %v, want Wall=%d Counter=%d", after, before.Wall, before.Counter+1)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "hlc.json" {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("the directory should contain only hlc.json, actual %v", names)
	}
}
