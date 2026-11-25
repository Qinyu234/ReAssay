package filesystem

import (
	"context"
	"testing"

	"reassay/world"
)

func noInterrupt(t *testing.T, chain *world.Chain, what string) {
	t.Helper()
	if interrupt, ok, err := chain.Interrupted(); err != nil {
		t.Fatalf("%s: reading the marker failed: %v", what, err)
	} else if ok {
		t.Fatalf("%s: must not leave a marker, found %q", what, interrupt.Cmd)
	}
}

func TestWriteLeavesNoMarker(t *testing.T) {
	manager, _, chain := newManager(t, nil)

	if reply := manager.Write(context.Background(), "a.txt", "hello", ""); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	noInterrupt(t, chain, "write succeeded")

	if reply := manager.Edit(context.Background(), "a.txt", "missing text", "x", ""); reply.Err == nil {
		t.Fatal("edit should refuse because old text is not found")
	}
	noInterrupt(t, chain, "edit denied")

	if reply := manager.Edit(context.Background(), "a.txt", "hello", "world", ""); reply.Err != nil {
		t.Fatalf("edit: %v", reply.Err)
	}
	noInterrupt(t, chain, "edit succeeded")
}

func TestBashLeavesNoMarker(t *testing.T) {
	manager, _, chain := newManager(t, nil)

	runScript(t, manager, "echo hi > a.txt")
	noInterrupt(t, chain, "bash succeeded")

	if reply := manager.Run(t.Context(), "echo hi > nope/b.txt", ""); reply.Err == nil && reply.Exit == 0 {
		t.Fatal("should fail when the parent directory is missing")
	}
	noInterrupt(t, chain, "bash failed without changes")

	runScript(t, manager, "echo two > a.txt")
	if _, err := chain.Undo(manager.world); err != nil {
		t.Fatalf("undo: %v", err)
	}
	noInterrupt(t, chain, "undo succeeded")
}
