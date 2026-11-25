package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInterruptMarkerCorrupt(t *testing.T) {
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(chain.Path()), "pending.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := chain.Interrupted(); err == nil || ok {
		t.Fatalf("corrupt marker should report an error: ok=%v err=%v", ok, err)
	}
}
