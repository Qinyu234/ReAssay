package world

import (
	"bytes"
	"strings"
	"testing"
)

func TestMergeExternalSpliceIsMinimal(t *testing.T) {
	w := tempWorld(t)
	body := []byte(strings.Repeat("0123456789", 200) + "\n")
	if err := w.WriteBytes("big.txt", body); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	changed := append([]byte(nil), body...)
	changed[1000] = 'X'
	if err := w.WriteBytes("big.txt", changed); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 {
		t.Fatalf("pairs = %d, want 1", len(pairs))
	}
	forward := pairs[0].Forward
	if forward.Kind != KindSplice {
		t.Fatalf("forward = %+v, want a splice", forward)
	}
	if len(forward.Content) > 2 || forward.Drop > 2 {
		t.Fatalf("slice is not small enough: content=%q drop=%d", forward.Content, forward.Drop)
	}
	if err := pairs[0].Inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err := w.ReadBytes("big.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatal("undo did not restore the exact bytes")
	}
}
