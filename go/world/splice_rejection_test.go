package world

import (
	"strings"
	"testing"
)

func TestSpliceRejectsOutOfBounds(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	for _, op := range []Op{
		{Kind: KindSplice, Path: "p", Off: 2, Drop: 2},
		{Kind: KindSplice, Path: "p", Off: 4},
	} {
		if err := op.Apply(w); err == nil {
			t.Fatalf("%+v succeeded despite being out of bounds", op)
		}
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Fatalf("file changed after an out-of-bounds failure: %q", got)
	}
}

func TestSpliceInverseRejectsEmptyInsert(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	_, err := (Op{Kind: KindSplice, Path: "p", Off: 1, Drop: 1}).Inverse(w)
	if err == nil || !strings.Contains(err.Error(), "insert segment is empty") {
		t.Fatalf("inverse error = %v, want rejection of an empty insertion", err)
	}
}
