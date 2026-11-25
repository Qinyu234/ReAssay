package world

import (
	"bytes"
	"testing"
)

func TestSpliceRestoreIsContentAnchored(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	edit := Op{Kind: KindSplice, Path: "p", Off: 1, Drop: 1, Content: []byte("XY")}
	inverse, err := edit.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := edit.Apply(w); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("zz-aXYc")); err != nil {
		t.Fatal(err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("inverse: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "zz-abc" {
		t.Fatalf("content anchoring landed in the wrong place: %q", got)
	}
}
