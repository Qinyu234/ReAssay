package main

import (
	"fmt"
	"sync"
	"testing"
)

// TestConcurrentEditsStayLinear fires many concurrent edits at the same path and
// asserts the journal stays a single linear chain: no fork and no lost update.
//
// Before the single-owner command loop, read-latest and append were not atomic
// (edit.go appendEditFrame/appendDelta). Two concurrent edits could anchor to
// the same parent (a fork) or a later undo could restore a stale prior value —
// the "concurrent error" class this design explicitly rejects.
//
// The fix borrows Temporal's deterministic-runner guarantee: one task at a time,
// in delivery order, so causal order never depends on wall-clock batching
// (docs/develop/go/best-practices/multithreading). Adapted from temporalio/sdk-go
// (MIT, © Temporal Technologies Inc.).
func TestConcurrentEditsStayLinear(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	defer server.Close()

	before := len(server.Journal.Snapshots())

	const n = 24
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// result/err ignored: we only care about chain integrity under races
			_, _ = server.dispatch("input", "shared.md", fmt.Sprintf("edit %d\n", i))
		}(i)
	}
	wg.Wait()

	frames := server.Journal.Snapshots()
	if len(frames) != before+n {
		t.Fatalf("expected %d frames, got %d (a concurrent append was lost or duplicated)", before+n, len(frames))
	}

	// chain must be strictly linear: each frame's parent == the prior frame id
	for i := 1; i < len(frames); i++ {
		if frames[i].Parent != frames[i-1].ID {
			t.Fatalf("frame %d forks: parent=%s prior=%s — concurrent race not serialized",
				i, ShortID(frames[i].Parent), ShortID(frames[i-1].ID))
		}
	}

	// no parent may have more than one child (the TOCTOU fork symptom)
	children := map[string]int{}
	for _, f := range frames {
		if f.Parent != "" {
			children[f.Parent]++
		}
	}
	for p, c := range children {
		if c > 1 {
			t.Fatalf("parent %s has %d children — fork detected", ShortID(p), c)
		}
	}

	// final world must equal the last-appended frame's blob (no lost update)
	last := frames[len(frames)-1]
	final := server.Journal.Projected()
	if final["shared.md"] != last.Forward[0].After {
		t.Fatalf("final world does not match last frame: %s vs %s",
			ShortID(final["shared.md"]), ShortID(last.Forward[0].After))
	}

	// replay must be deterministic / stable
	if again := server.Journal.Projected(); again["shared.md"] != final["shared.md"] {
		t.Fatalf("replay is not stable across calls")
	}
}
