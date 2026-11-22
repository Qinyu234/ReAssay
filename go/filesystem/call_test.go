package filesystem

// 模型 tool call 的 id 必须一路落进链记录。

import (
	"context"
	"testing"
)

// Run 的 call 落到链尾。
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
		t.Fatalf("链尾 call = %q, want c1", tail.Call)
	}
}

// Write 的 call 落到链尾。
func TestWriteRecordsCallID(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	if reply := manager.Write("a.txt", "hello", "c2"); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	tail, ok, err := chain.Tail()
	if err != nil || !ok {
		t.Fatalf("tail: ok=%v err=%v", ok, err)
	}
	if tail.Call != "c2" {
		t.Fatalf("链尾 call = %q, want c2", tail.Call)
	}
}
