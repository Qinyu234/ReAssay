package main

import (
	"errors"
	"strings"
	"testing"
)

// TestCommitRefusesAStaleFrame is the guard that makes concurrent execution
// possible later: a frame may only replace the value it was computed against.
func TestCommitRefusesAStaleFrame(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	latest, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the demo seed must leave a checkpoint")
	}

	stale := Change{Path: "conflict.md", Before: "blob-is-not-there", After: "other"}
	frame := SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID:       DeltaID(latest.ID, []Change{stale}, []Change{stale.Invert()}, "stale"),
		Parent:   latest.ID,
		Forward:  []Change{stale},
		Backward: []Change{stale.Invert()},
	}
	err := server.World.commitFrame(server.Journal, frame)
	var conflict ConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("a frame built against another world must be refused, got %v", err)
	}
	if conflict.Path != "conflict.md" {
		t.Fatalf("the conflict must name the value, got %+v", conflict)
	}
	// The class has to survive the trip through fmt, or a caller that only logs
	// the error loses the one thing it can act on.
	if conflict.Kind() != CodeConflict || !strings.Contains(err.Error(), CodeConflict) {
		t.Fatalf("the refusal must read as a conflict, got %q / %q", conflict.Kind(), err.Error())
	}
	if got := len(server.Journal.Snapshots()); got != 1 {
		t.Fatalf("a refused commit must not enter the log, got %d frames", got)
	}
}

// TestConflictPolicyFollowsReversibility is the rule the user drew: what stays
// inside can be re-driven by the orchestrator, what leaves cannot be driven
// twice, so the broker records it and stops.
func TestConflictPolicyFollowsReversibility(t *testing.T) {
	reversible, _ := CapabilityFor("write")
	if code, retry := conflictCode(reversible); code != CodeConflict || !retry {
		t.Fatalf("a local change is re-driven, got %q retry=%v", code, retry)
	}

	external := &Capability{Name: "http", External: true}
	if code, retry := conflictCode(external); code != CodeConflictIrreversible || retry {
		t.Fatalf("an external effect is recorded and stopped, got %q retry=%v", code, retry)
	}

	if !retryableCode(CodeConflict) {
		t.Fatal("a re-drivable conflict must be retried")
	}
	if retryableCode(CodeConflictIrreversible) {
		t.Fatal("an irreversible conflict must never be retried")
	}
	if !permanentCodes[CodeConflictIrreversible] {
		t.Fatal("the irreversible class must be in the permanent table")
	}
}
