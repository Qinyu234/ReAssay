package filesystem

import (
	"context"
	"testing"

	"reassay/codemode"
)

func TestRunProgramBindsPrincipalAndProvenance(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	program, err := codemode.Compile("user-42", "echo hi > a.txt && cat a.txt")
	if err != nil {
		t.Fatal(err)
	}
	reply := manager.RunProgram(context.Background(), program, "call-1")
	if reply.Err != nil {
		t.Fatal(reply.Err)
	}
	if len(reply.Provenance) != 2 {
		t.Fatalf("provenance = %d", len(reply.Provenance))
	}
	for _, proof := range reply.Provenance {
		if proof.UserID != "user-42" {
			t.Fatalf("proof user_id = %q", proof.UserID)
		}
	}
	if reply.Provenance[0].Seq == 0 || len(reply.Provenance[0].Effects) != 1 {
		t.Fatalf("write proof = %+v", reply.Provenance[0])
	}
	if reply.Provenance[1].Seq != 0 {
		t.Fatalf("read proof has chain seq: %+v", reply.Provenance[1])
	}
	tail, ok, err := chain.Tail()
	if err != nil || !ok {
		t.Fatalf("tail: ok=%v err=%v", ok, err)
	}
	if tail.Owner != "user-42" || tail.Call != "call-1" {
		t.Fatalf("tail identity = owner %q call %q", tail.Owner, tail.Call)
	}
	if err := chain.Verify(); err != nil {
		t.Fatal(err)
	}
}

func TestRunProgramRejectsNilProgram(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := manager.RunProgram(context.Background(), nil, "call-1")
	if reply.Err == nil || reply.Exit == 0 {
		t.Fatalf("nil program reply = %+v", reply)
	}
}
