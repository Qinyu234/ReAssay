// Benchmarks for the replay path. The single real cost that scales with history
// length is "list every frame's world": the old handler called FrameFiles(i) once
// per frame, and each FrameFiles replays from the nearest checkpoint, so listing
// N frames was O(n^2). FrameFilesAll does one O(n) forward pass instead.
//
// Run: go test -bench=. -benchmem ./...
package main

import (
	"fmt"
	"testing"
)

// benchChain writes one anchor plus n delta frames (each edits a.md) and returns
// the opened journal. Used by the replay benchmarks to compare costs at scale.
func benchChain(b *testing.B, n int) *Journal {
	b.Helper()
	dir := b.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		b.Fatal(err)
	}
	journal, err := OpenJournal(dir + "/journal.jsonl")
	if err != nil {
		b.Fatal(err)
	}
	files := map[string]string{}
	for k, v := range demoFiles {
		blob, err := store.Put([]byte(v))
		if err != nil {
			b.Fatal(err)
		}
		files[k] = blob
	}
	anchor := SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot, ID: SnapshotID("", files),
		Parent: "", At: 1, Origin: "seed", Files: files,
	}
	if err := journal.Append(anchor); err != nil {
		b.Fatal(err)
	}
	cur := copyFiles(files)
	for i := 0; i < n; i++ {
		content := fmt.Sprintf("edited line %d\n", i)
		after, err := store.Put([]byte(content))
		if err != nil {
			b.Fatal(err)
		}
		change := Change{Path: "a.md", Before: cur["a.md"], After: after}
		frame := SnapshotRecord{
			V: FormatVersion, Kind: KindSnapshot,
			ID:       DeltaID(anchor.ID, []Change{change}, []Change{change.Invert()}, "edit a.md"),
			Parent:   anchor.ID, At: int64(2 + i), Origin: "edit",
			Forward:  []Change{change},
			Backward: []Change{change.Invert()},
		}
		if err := journal.Append(frame); err != nil {
			b.Fatal(err)
		}
		cur["a.md"] = after
	}
	return journal
}

func BenchmarkFrameFilesAll(b *testing.B) {
	j := benchChain(b, 2000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = j.FrameFilesAll()
	}
}

// BenchmarkFrameFilesPerFrame is the pre-optimisation reference: one replay per
// frame. It should be visibly slower and grow quadratically with history length.
func BenchmarkFrameFilesPerFrame(b *testing.B) {
	j := benchChain(b, 2000)
	records := j.Snapshots()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for k := range records {
			_ = j.FrameFiles(k)
		}
	}
}
