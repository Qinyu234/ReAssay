package world

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func assertFinalAtomicWrite(t *testing.T, w *World, want string) {
	t.Helper()
	var final []byte
	var err error
	for attempt := 0; attempt < 20; attempt++ {
		final, err = w.ReadBytes("big.txt")
		if err == nil {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(final) != want {
		t.Fatalf("content length %d after the last write, want the full new content", len(final))
	}
	leftovers, err := filepath.Glob(filepath.Join(w.Root(), ".reassay-write-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(leftovers) != 0 {
		t.Fatalf("temp files left behind after the write: %v", leftovers)
	}
}
