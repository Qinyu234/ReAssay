package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentEditsStayLinear(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	defer server.Close()

	before := len(server.Journal.Snapshots())

	const n = 64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			_, _ = server.dispatch("input", "shared.md", fmt.Sprintf("edit %d\n", i))
		}(i)
	}
	wg.Wait()

	frames := server.Journal.Snapshots()
	if len(frames) != before+n {
		t.Fatalf("expected %d frames, got %d (a concurrent append was lost or duplicated)", before+n, len(frames))
	}

	for i := 1; i < len(frames); i++ {
		if frames[i].Parent != frames[i-1].ID {
			t.Fatalf("frame %d forks: parent=%s prior=%s — concurrent race not serialized",
				i, ShortID(frames[i].Parent), ShortID(frames[i-1].ID))
		}
	}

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

	last := frames[len(frames)-1]
	final := server.Journal.Projected()
	if final["shared.md"] != last.Forward[0].After {
		t.Fatalf("final world does not match last frame: %s vs %s",
			ShortID(final["shared.md"]), ShortID(last.Forward[0].After))
	}

	if again := server.Journal.Projected(); again["shared.md"] != final["shared.md"] {
		t.Fatalf("replay is not stable across calls")
	}
}
