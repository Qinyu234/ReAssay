package world_test

import (
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func newFuzzResolveWorld(f *testing.F) *world.World {
	parent := f.TempDir()
	outside := filepath.Join(parent, "outside.txt")
	if err := os.WriteFile(outside, []byte("OUTSIDE-SENTINEL"), 0o644); err != nil {
		f.Fatalf("write outside sentinel: %v", err)
	}
	w, err := world.Open(filepath.Join(parent, "world"))
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	if err := w.WriteBytes("known.txt", []byte("INSIDE-KNOWN")); err != nil {
		f.Fatalf("write known file: %v", err)
	}
	return w
}

func fuzzResolveSeeds() []string {
	return []string{
		"known.txt",
		"",
		"../outside.txt",
		`..\outside.txt`,
		"/outside.txt",
		`C:\outside.txt`,
		"a/../outside.txt",
		"known.txt/",
		".env",
		`\\?\C:\outside.txt`,
	}
}
