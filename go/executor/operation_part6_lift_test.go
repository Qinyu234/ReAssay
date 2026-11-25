package executor

import (
	"reassay/perm"
	"strings"
	"testing"
)

type reassayLitc9030683Capture struct {
	v0 perm.Capability
	v1 *Executor
	v2 struct {
		name string

		call Call
		want string
	}
}

func (__liftctx *reassayLitc9030683Capture) reassayLitc9030683(t *testing.T) {
	op, err := __liftctx.v1.plan(__liftctx.v0, "s1", __liftctx.v2.call)
	if err == nil || !op.Denied {
		t.Fatalf("not denied: op=%+v err=%v", op, err)
	}
	if !strings.Contains(op.Reason, __liftctx.v2.want) {
		t.Fatalf("reason = %q, want it to contain %q", op.Reason, __liftctx.v2.want)
	}
}
