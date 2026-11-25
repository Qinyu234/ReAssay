package filesystem

import (
	"context"
	"testing"
)

func TestRunRecordsCallID(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	if reply := manager.Run(context.Background(), "echo hi > a.txt", "c1"); reply.Err != nil {
		t.Fatalf("run: %v", reply.Err)
	}
	tail, ok, err := chain.Tail()
	if err != nil || !ok {
		t.Fatalf("tail: ok=%v err=%v", ok, err)
	}
	if tail.Call != "c1" {
		t.Fatalf("chain tail call = %q, want c1", tail.Call)
	}
}

func TestWriteRecordsCallID(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	if reply := manager.Write(context.Background(), "a.txt", "hello", "c2"); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	tail, ok, err := chain.Tail()
	if err != nil || !ok {
		t.Fatalf("tail: ok=%v err=%v", ok, err)
	}
	if tail.Call != "c2" {
		t.Fatalf("chain tail call = %q, want c2", tail.Call)
	}
}
