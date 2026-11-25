package world

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadBaselineBadJSON(t *testing.T) {
	w := tempWorld(t)
	path := filepath.Join(w.State(), "baseline.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, _, err := w.LoadBaseline()
	if err == nil {
		t.Fatal("malformed JSON must error instead of pretending there is no baseline")
	}
	if !strings.Contains(err.Error(), "failed to parse baseline.json") {
		t.Fatalf("error text = %q, missing \"failed to parse baseline.json\"", err)
	}
	for _, leak := range []string{w.Root(), filepath.ToSlash(w.Root()), w.State()} {
		if leak != "" && strings.Contains(err.Error(), leak) {
			t.Fatalf("error message leaks the host path %q: %v", leak, err)
		}
	}
}
