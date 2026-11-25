package world_test

import (
	"bytes"
	"reflect"
	"testing"

	"reassay/world"
)

type reassayLita6a2aafdCapture struct {
	v0 untyped
	v1 *world.World
	v2 untyped
}

func (__liftctx *reassayLita6a2aafdCapture) reassayLita6a2aafd(t *testing.T, prior, content []byte) {
	if _raAny(func() bool {
		return len(prior) > __liftctx.v0
	}, func() bool {
		return len(content) > __liftctx.v0
	}, func() bool {
		return len(prior)+len(content) > __liftctx.v0
	}) {
		t.Skip()
	}

	if err := __liftctx.v1.WriteBytes(__liftctx.v2, prior); err != nil {
		t.Fatalf("reset file: %v", err)
	}
	op, ok := world.SpliceOp(__liftctx.v2, prior, content)
	if !ok {
		return
	}
	if len(op.Content) == 0 {
		t.Fatalf("SpliceOp returned ok with an empty insertion; no locatable inverse")
	}
	again, okAgain := world.SpliceOp(__liftctx.v2, prior, content)
	if !okAgain || !reflect.DeepEqual(op, again) {
		t.Fatalf("SpliceOp is not deterministic: %+v vs %+v", op, again)
	}
	if err := op.Apply(__liftctx.v1); err != nil {
		t.Fatalf("apply splice: %v", err)
	}
	got, err := __liftctx.v1.ReadBytes(__liftctx.v2)
	if err != nil {
		t.Fatalf("read after splice: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("splice roundtrip mismatch: len(prior)=%d len(content)=%d off"+
			"=%d drop=%d len(insert)=%d len(got)=%d", len(prior), len(content), op.Off, op.Drop, len(op.Content), len(got))
	}
}
