package auth

import (
	"reflect"
	"testing"
)

type reassayLit1224af02Capture struct {
	v0 Rights
	v1 struct {
		name string

		child Options
	}
}

func (__liftctx *reassayLit1224af02Capture) reassayLit1224af02(t *testing.T) {
	got := mustAttenuate(t, __liftctx.v0, mustGrant(t, __liftctx.v1.child))
	if !reflect.DeepEqual(got.read, __liftctx.v1.child.Read) {
		t.Errorf("derived rights should keep the child's read patterns, got %v", got.read)
	}
	if got.MaxBytes() != __liftctx.v1.child.MaxBytes || got.MaxAtoms() != __liftctx.v1.child.MaxAtoms {
		t.Errorf("derived rights should keep the child's budget, got %d/%d", got.MaxBytes(), got.MaxAtoms())
	}
}
