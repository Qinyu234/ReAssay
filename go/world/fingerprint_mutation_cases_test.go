package world

import (
	"os"
	"path/filepath"
	"testing"
)

var fingerprintMutations = []struct {
	name   string
	mutate func(t *testing.T, w *World)
}{
	{
		name: "change content",
		mutate: func(t *testing.T, w *World) {
			writeState(t, w, "objects/aa/bb", "tampered")
		},
	},
	{
		name: "add file",
		mutate: func(t *testing.T, w *World) {
			writeState(t, w, "objects/cc/dd", "new blob")
		},
	},
	{
		name: "remove file",
		mutate: func(t *testing.T, w *World) {
			if err := os.Remove(filepath.Join(w.State(), "hidden", "a.txt")); err != nil {
				t.Fatal(err)
			}
		},
	},
	{
		name: "change filename case",
		mutate: func(t *testing.T, w *World) {
			from := filepath.Join(w.State(), "nested", "deep", "file.txt")
			to := filepath.Join(w.State(), "nested", "deep", "FILE.txt")
			if err := os.Rename(from, to); err != nil {
				t.Fatal(err)
			}
		},
	},
	{
		name: "remove chain",
		mutate: func(t *testing.T, w *World) {
			if err := os.Remove(filepath.Join(w.State(), "chain.jsonl")); err != nil {
				t.Fatal(err)
			}
		},
	},
	{
		name: "remove pending marker",
		mutate: func(t *testing.T, w *World) {
			if err := os.Remove(filepath.Join(w.State(), "pending.json")); err != nil {
				t.Fatal(err)
			}
		},
	},
}
