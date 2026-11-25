package world

import (
	"bytes"
	"testing"
)

func spliceRoundTrip(t *testing.T, prior []byte, op Op) {
	t.Helper()
	w := tempWorld(t)
	if err := w.WriteBytes("p", prior); err != nil {
		t.Fatal(err)
	}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, prior) {
		t.Fatalf("after undo = %q, want %q", got, prior)
	}
}
