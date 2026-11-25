package world

import (
	"strings"
	"testing"
)

func TestSpliceRestoreRejectsAmbiguousContent(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("ab--ab")); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("Z"), Post: []byte("ab"), Off: 2, Hint: 99}
	if err := op.Apply(w); err == nil || !strings.Contains(err.Error(), "refusing to guess") {
		t.Fatalf("apply error = %v, want an ambiguity error", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ab--ab" {
		t.Fatalf("file changed after the rejection: %q", got)
	}

	op.Hint = 4
	if err := op.Apply(w); err != nil {
		t.Fatalf("hint anchoring failed: %v", err)
	}
	got, err = w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ab--Z" {
		t.Fatalf("hint anchoring result = %q", got)
	}

	if err := w.WriteBytes("p", []byte("ab--ab")); err != nil {
		t.Fatal(err)
	}
	exact := Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("Z"), Post: []byte("ab"), Off: 0, Hint: 99}
	if err := exact.Apply(w); err != nil {
		t.Fatalf("Off exact hit failed: %v", err)
	}
	got, err = w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "Z--ab" {
		t.Fatalf("Off exact hit result = %q", got)
	}
}
