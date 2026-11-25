package world_test

import (
	"bytes"
	"reflect"
	"testing"

	"reassay/world"
)

func FuzzSpliceOp(f *testing.F) {
	const maxTotal = 64 << 10

	w, err := world.Open(f.TempDir())
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	const path = "fuzz/splice.bin"

	f.Add([]byte("hello world"), []byte("hello brave world"))
	f.Add([]byte{}, []byte("brand new file"))
	f.Add([]byte("delete me"), []byte{})
	f.Add([]byte{0x00, 0x01, 0x02, 0x03}, []byte{0xff, 0x00, 0x02, 0x03, 0x04})

	f.Fuzz(func(t *testing.T, prior, content []byte) {
		if len(prior) > maxTotal || len(content) > maxTotal || len(prior)+len(content) > maxTotal {
			t.Skip()
		}

		if err := w.WriteBytes(path, prior); err != nil {
			t.Fatalf("reset file: %v", err)
		}
		op, ok := world.SpliceOp(path, prior, content)
		if !ok {
			return
		}
		if len(op.Content) == 0 {
			t.Fatalf("SpliceOp returned ok with an empty insertion; no locatable inverse")
		}
		again, okAgain := world.SpliceOp(path, prior, content)
		if !okAgain || !reflect.DeepEqual(op, again) {
			t.Fatalf("SpliceOp is not deterministic: %+v vs %+v", op, again)
		}
		if err := op.Apply(w); err != nil {
			t.Fatalf("apply splice: %v", err)
		}
		got, err := w.ReadBytes(path)
		if err != nil {
			t.Fatalf("read after splice: %v", err)
		}
		if !bytes.Equal(got, content) {
			t.Fatalf("splice roundtrip mismatch: len(prior)=%d len(content)=%d off=%d drop=%d len(insert)=%d len(got)=%d",
				len(prior), len(content), op.Off, op.Drop, len(op.Content), len(got))
		}
	})
}
