package filesystem

import (
	"context"
	"testing"
)

func TestUndoCreatedFileKeepsHiddenPreImage(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"p": "original\n"})

	runScript(t, manager, "rm p")
	runScript(t, manager, "echo NEW > p")

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("undo two steps: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatalf("cannot read p after undo: %v", err)
	}
	if string(got) != "original\n" {
		t.Fatalf("content is wrong after undo: %q, should be %q (the hidden preimage was clobbered)", got, "original\n")
	}
}

func TestUndoCreatedByCpKeepsHiddenPreImage(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"src": "S\n", "d": "old\n"})

	runScript(t, manager, "rm d")
	runScript(t, manager, "cp src d")

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("undo two steps: %v", err)
	}
	got, err := w.ReadBytes("d")
	if err != nil {
		t.Fatalf("cannot read d after undo: %v", err)
	}
	if string(got) != "old\n" {
		t.Fatalf("content is wrong after undo: %q, should be %q", got, "old\n")
	}
}

func TestRmdirOnRegularFileFails(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"f.txt": "keep me\n"})

	reply := manager.Run(context.Background(), "rmdir f.txt", "")
	if reply.Err == nil && reply.Exit == 0 {
		t.Fatal("rmdir succeeded on a regular file")
	}
	got, err := w.ReadBytes("f.txt")
	if err != nil {
		t.Fatalf("file was deleted: %v", err)
	}
	if string(got) != "keep me\n" {
		t.Fatalf("file was modified: %q", got)
	}
	if records, err := chain.Records(); err != nil || len(records) != 0 {
		t.Fatalf("extra records on the chain: %d, %v", len(records), err)
	}
}

func TestUnlinkLeavesNoHiddenCopy(t *testing.T) {
	manager, w, chain := newManager(t, nil)

	runScript(t, manager, "echo hi > fresh.txt")
	if w.IsHidden("fresh.txt") {
		t.Fatal("not deleted yet, fresh.txt must not be in the hidden set")
	}
	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if w.IsHidden("fresh.txt") {
		t.Fatal("after undoing a creating write, fresh.txt must not be in hidden")
	}
	if _, err := w.ReadBytes("fresh.txt"); err == nil {
		t.Fatal("after undoing a creating write, fresh.txt should not exist")
	}
}
