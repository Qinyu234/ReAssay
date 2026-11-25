package world

import "testing"

type reassayLitadde3f77Capture struct {
	v0 struct {
		kind Kind

		op Op
	}
}

func (__liftctx *reassayLitadde3f77Capture) reassayLitadde3f77(t *testing.T) {
	w := tempWorld(t)
	if err := __liftctx.v0.op.Apply(w); err == nil {
		t.Fatalf("%s returned nil for a missing file; the before-image read error was swallowed", __liftctx.v0.kind)
	}
	files, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("%s left files behind after failing: %v", __liftctx.v0.kind, files)
	}
}
