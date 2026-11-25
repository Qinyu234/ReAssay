package world

import (
	"strings"
	"testing"
)

func assertJunctionNotListed(t *testing.T, w *World) {
	t.Helper()
	files, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name == "link" || strings.HasPrefix(name, "link/") {
			t.Fatalf("junction leaked into List: %v", files)
		}
	}
	entries, err := w.ListDir("")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		if strings.Contains(name, "link") {
			t.Fatalf("junction leaked into ListDir: %v", entries)
		}
	}
}
