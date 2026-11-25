package world

import (
	"bytes"
	"testing"
)

func TestMergeExternalEmptiedFileFallsBackToRedirect(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p.txt", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p.txt", nil); err != nil {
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
	if len(pairs) != 1 || pairs[0].Forward.Kind != KindRedirect || len(pairs[0].Forward.Content) != 0 {
		t.Fatalf("pairs = %+v, want a single empty-content redirect", pairs)
	}
	if err := pairs[0].Inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err := w.ReadBytes("p.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Fatalf("after undo = %q", got)
	}
}
