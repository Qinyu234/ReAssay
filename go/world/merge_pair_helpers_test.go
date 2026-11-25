package world

import (
	"bytes"
	"testing"
)

func assertMergePairRoundTrip(t *testing.T, w *World, pair Pair, prior, content []byte) {
	t.Helper()
	if err := w.WriteBytes("p", prior); err != nil {
		t.Fatal(err)
	}
	if err := pair.Forward.Apply(w); err != nil {
		t.Fatalf("forward: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(content) {
		t.Fatalf("forward replay = %q, want %q", got, content)
	}
	if err := pair.Inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err = w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(prior) {
		t.Fatalf("inverse = %q, want %q", got, prior)
	}
}
