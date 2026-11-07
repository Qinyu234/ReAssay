package main

import (
	"errors"
	"testing"
)

// The pool is the kernel's ledger: every instruction that passed through it, in
// order, with what became of it. Frames are an index over the pool for time
// travel, so a frame the pool cannot explain is a world change nobody asked for.

// TestNoOpSaveEntersThePool is the case that used to be dropped before the kernel
// saw it: a save that changes nothing. It is still an instruction, it is still
// recorded, and it still produces no frame — so the timeline gains no step.
func TestNoOpSaveEntersThePool(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	frames := len(server.Journal.Snapshots())

	if status, err := server.dispatchAt("save", "once.md", "same body\n", ""); err != nil || status != "ok" {
		t.Fatalf("the first save must land, got %q / %v", status, err)
	}
	pool := server.Journal.Pool()
	if len(pool) != 1 || pool[0].Frame == "" || pool[0].Effect != EffectOK {
		t.Fatalf("the first save must be a completed instruction with a frame, got %+v", pool)
	}

	if status, err := server.dispatchAt("save", "once.md", "same body\n", ""); err != nil || status != "nochange" {
		t.Fatalf("the second save must report nochange, got %q / %v", status, err)
	}
	if got := len(server.Journal.Snapshots()); got != frames+1 {
		t.Fatalf("a no-op save must not add a timeline step: %d frames, want %d", got, frames+1)
	}

	pool = server.Journal.Pool()
	if len(pool) != 2 {
		t.Fatalf("both inscriptions must be in the pool, got %d", len(pool))
	}
	second := pool[1]
	if second.Frame != "" {
		t.Fatalf("a no-op instruction must own no frame, got %q", second.Frame)
	}
	if second.Command == nil || second.Command.Instruction == "" {
		t.Fatalf("the no-op instruction must keep its own description, got %+v", second.Command)
	}
	if second.Effect != EffectOK {
		t.Fatalf("a no-op is a completed instruction, got %q", second.Effect)
	}
}

// TestUndoIsAnInstruction: undo used to write a frame straight into the history,
// which made it a world change with nobody's name on it. It is now a call like
// any other — authorized, recorded, and explained by the pool.
func TestUndoIsAnInstruction(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	if _, err := server.dispatchAt("save", "u.md", "first\n", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := server.dispatchAt("save", "u.md", "second\n", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := server.dispatchAt("undo", "u.md", "", ""); err != nil {
		t.Fatalf("undo must succeed, got %v", err)
	}

	pool := server.Journal.Pool()
	last := pool[len(pool)-1]
	if last.Command == nil || last.Command.Origin != "undo" {
		t.Fatalf("the undo must enter the pool as an instruction, got %+v", last.Command)
	}
	if last.Frame == "" {
		t.Fatal("the undo must own the frame that reverts the world")
	}
	if last.Effect != EffectOK {
		t.Fatalf("the undo must conclude successfully, got %q", last.Effect)
	}
	// The undo names the manifest the reverted frame recorded, not a shape the
	// handler guessed: a save is reverted by the `write` its capability declared,
	// and that path goes through the registry like any other call.
	manifest, err := server.Registry.Lookup(last.Command.Manifest)
	if err != nil {
		t.Fatalf("the undo must name a manifest the registry holds, got %q", last.Command.Manifest)
	}
	if _, err := CapabilityFor(manifest.Body.Impl); err != nil {
		t.Fatalf("the undo must name a runnable capability, got %q: %v", last.Command.Manifest, err)
	}
	if last.Command.Manifest != "write@v1" {
		t.Fatalf("undoing a save must replay the write it declared, got %q", last.Command.Manifest)
	}

	// The world is back, and every frame is explained by the pool.
	if _, present := server.Journal.Projected()["u.md"]; !present {
		t.Fatal("undoing the second save must leave the first content in place")
	}
	if result := server.Journal.Verify(nil); !result.OK() {
		t.Fatalf("a journal written by the kernel must verify, got %+v", result.Issues)
	}
}

// TestOrphanFrameIsRejected: a diff frame must name a call the pool holds. This
// is the check that keeps frames subordinate to instructions.
func TestOrphanFrameIsRejected(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	latest, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the demo seed must leave a checkpoint")
	}
	forward := Change{Path: "ghost.md", Before: "", After: "deadbeef"}
	ghost := SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID:          DeltaID(latest.ID, []Change{forward}, []Change{forward.Invert()}, "ghost"),
		Parent:      latest.ID,
		Origin:      "ghost",
		Instruction: "ghost",
		CallID:      "c-nobody",
		Forward:     []Change{forward},
		Backward:    []Change{forward.Invert()},
	}
	if err := server.World.commitFrame(server.Journal, ghost); err != nil {
		t.Fatal(err)
	}

	result := server.Journal.Verify(nil)
	found := false
	for _, issue := range result.Issues {
		if issue.Code == IssueOrphanFrame {
			found = true
		}
	}
	if !found {
		t.Fatalf("a frame with no instruction in the pool must be reported, got %+v", result.Issues)
	}
}

// TestStaleWriteIsRecordedNotSilentlyRejected: a reader may render a stale
// world; a writer may not commit against one. The refusal is a message in the
// pool, not a 409 that leaves no trace.
func TestStaleWriteIsRecordedNotSilentlyRejected(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	if _, err := server.dispatchAt("save", "p.md", "one\n", ""); err != nil {
		t.Fatal(err)
	}
	base, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("a save must leave a frame to render from")
	}
	// Somebody else moves the world after the editor rendered `base`.
	if _, err := server.dispatchAt("save", "p.md", "two\n", ""); err != nil {
		t.Fatal(err)
	}

	if _, err := server.dispatchAt("save", "p.md", "three\n", base.ID); !errors.Is(err, errSuperseded) {
		t.Fatalf("a save computed against an old frame must be refused, got %v", err)
	}

	pool := server.Journal.Pool()
	last := pool[len(pool)-1]
	if last.Command == nil {
		t.Fatal("the refused instruction must still be in the pool")
	}
	if last.Command.Base != base.ID {
		t.Fatalf("the pool must keep the world it was computed against, got %q", last.Command.Base)
	}
	if last.Effect != EffectClosed {
		t.Fatalf("a refused attempt is concluded, not left open, got %q", last.Effect)
	}
	if last.Code != CodeSuperseded {
		t.Fatalf("the class must say why, got %q", last.Code)
	}

	blob, present := server.Journal.Projected()["p.md"]
	if !present {
		t.Fatal("the file must still be there")
	}
	body, err := server.Store.Get(blob)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "two\n" {
		t.Fatalf("a stale write must not overwrite the newer content, got %q", body)
	}
}

// TestPoolFoldsEveryRecordOfOneCall: the pool is one entry per instruction, with
// the attempts nested under it — not one entry per log line.
func TestPoolFoldsEveryRecordOfOneCall(t *testing.T) {
	server := flakyServer(t)
	flaky.arm(2)
	out, err := invokeFlaky(server)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("the flaky call must eventually succeed, got %+v", out)
	}

	pool := server.Journal.Pool()
	if len(pool) != 1 {
		t.Fatalf("one instruction, got %d pool entries", len(pool))
	}
	entry := pool[0]
	if entry.Command == nil {
		t.Fatal("the entry must keep the instruction that arrived")
	}
	if len(entry.Attempts) != 6 {
		t.Fatalf("the entry must hold every record of the call, got %d", len(entry.Attempts))
	}
	if entry.Effect != EffectOK {
		t.Fatalf("the entry must read the conclusion, got %q", entry.Effect)
	}
}
