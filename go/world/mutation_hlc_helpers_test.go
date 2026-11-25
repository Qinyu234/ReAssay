package world

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"reassay/hlc"
)

func boundaryClock(t *testing.T, node string, wall int64, lastCounter uint32) *hlc.Clock {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clock.json")
	data, err := json.Marshal(map[string]any{
		"wall":    wall,
		"counter": lastCounter,
		"node":    "persisted-node",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := hlc.New(node, path)
	if err != nil {
		t.Fatalf("hlc.New: %v", err)
	}
	return c
}
