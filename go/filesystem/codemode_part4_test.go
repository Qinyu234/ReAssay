package filesystem

import (
	"context"
	"testing"
)

func TestRunProgramRejectsNilProgram(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := manager.RunProgram(context.Background(), nil, "call-1")
	if reply.Err == nil || reply.Exit == 0 {
		t.Fatalf("nil program reply = %+v", reply)
	}
}
