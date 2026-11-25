package executor

import (
	"reassay/perm"
	"testing"
)

type reassayLit179835f3Capture struct {
	v0 perm.Capability
	v1 struct {
		command string

		reversibility string
		checkpoint    bool
		denied        bool
	}
}

func (__liftctx *reassayLit179835f3Capture) reassayLit179835f3(t *testing.T) {
	op, err := (&Executor{}).plan(__liftctx.v0, "s1",
		Call{ID: "call-bash", Name: "bash", Arguments: `{"command":` + quoteJSON(t, __liftctx.v1.command) + `}`})
	if op.Denied != __liftctx.v1.denied {
		t.Fatalf("denied = %v, want %v (op=%+v err=%v)", op.Denied, __liftctx.v1.denied, op, err)
	}
	if op.Reversibility != __liftctx.v1.reversibility {
		t.Fatalf("reversibility = %q, want %q", op.Reversibility, __liftctx.v1.reversibility)
	}
	if op.NeedsCheckpoint != __liftctx.v1.checkpoint {
		t.Fatalf("needs checkpoint = %v, want %v", op.NeedsCheckpoint, __liftctx.v1.checkpoint)
	}
}
