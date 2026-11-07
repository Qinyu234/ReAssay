package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRunRecordsGoThroughTheActor(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	before := len(server.Journal.Runs())
	server.Close()

	if _, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "replay"}); !errors.Is(err, errClosed) {
		t.Fatalf("a closed writer must refuse the record, got %v", err)
	}
	if got := len(server.Journal.Runs()); got != before {
		t.Fatalf("nothing may be appended behind the actor's back: %d -> %d", before, got)
	}
}

func TestSeedGrantsAreNotBackdated(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	snapshot, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("no snapshot")
	}
	grants := server.Journal.Grants()
	if len(grants) == 0 {
		t.Fatal("the demo world needs grants to be runnable")
	}
	for _, grant := range grants {
		if grant.IssuedAt < snapshot.At {
			t.Fatalf("grant %s is backdated: issued %d, checkpoint %d", grant.GrantID, grant.IssuedAt, snapshot.At)
		}
	}
}

// TestStartupIssuesNoGrantsForAMount guards I-R4: a mounted deployment gets
// no self-issued authority. If it needs a grant, a human issues it as a
// recorded action; startup may not manufacture one to make the demo runnable.
func TestStartupIssuesNoGrantsForAMount(t *testing.T) {
	root := t.TempDir()
	worldDir := filepath.Join(root, "world")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	server, err := OpenServer(filepath.Join(root, "state"), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	if grants := server.Journal.Grants(); len(grants) != 0 {
		t.Fatalf("startup must not issue grants, got %d", len(grants))
	}
	var denied Denied
	if _, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "explore"}); !errors.As(err, &denied) {
		t.Fatalf("an un-granted variant must be denied, got %v", err)
	}
	if denied.Denial != DenialNoGrant {
		t.Fatalf("denial must be no_grant, got %s", denied.Denial)
	}
}
