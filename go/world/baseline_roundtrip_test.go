package world

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSaveBaselineRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("README.md", []byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("dir/a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	captured, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	at, err := w.SaveBaseline(captured)
	if err != nil {
		t.Fatalf("SaveBaseline: %v", err)
	}
	if at <= 0 {
		t.Fatalf("time = %d, want positive Unix milliseconds", at)
	}
	raw, err := os.ReadFile(filepath.Join(w.State(), "baseline.json"))
	if err != nil {
		t.Fatalf("baseline.json does not exist: %v", err)
	}
	if !strings.Contains(string(raw), `"files"`) || strings.Contains(string(raw), `"Files"`) {
		t.Fatalf("baseline.json has wrong field names: %s", raw)
	}

	snap, loadedAt, ok, err := w.LoadBaseline()
	if err != nil {
		t.Fatalf("LoadBaseline: %v", err)
	}
	if !ok {
		t.Fatal("baseline just written is missing when read back")
	}
	if loadedAt != at {
		t.Errorf("time = %d, want %d", loadedAt, at)
	}
	if !reflect.DeepEqual(snap.Files, captured.Files) {
		t.Errorf("files = %v, want %v", snap.Files, captured.Files)
	}
	if got := snap.Files["README.md"]; len(got) != 64 {
		t.Errorf("README.md digest = %q, want 64 hex characters", got)
	}
}
