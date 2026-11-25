package world

import (
	"os"
	"path/filepath"
	"testing"
)

func writeState(t *testing.T, w *World, relative, content string) {
	t.Helper()
	path := filepath.Join(w.State(), filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fingerprintNow(t *testing.T, w *World) string {
	t.Helper()
	fingerprint, err := w.Fingerprint()
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	return fingerprint
}

func baselineState(t *testing.T, w *World) {
	t.Helper()
	writeState(t, w, "chain.jsonl", "{\"seq\":1,\"cmd\":\"echo hi\"}\n")
	writeState(t, w, "objects/aa/bb", "blob")
	writeState(t, w, "hidden/a.txt", "old bytes")
	writeState(t, w, "pending.json", "{}")
	writeState(t, w, "nested/deep/file.txt", "x")
}
