package world

import (
	"strings"
	"testing"
)

func TestSpliceRestoreRejectsMissingAndEmptyPost(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	if err := (Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("X"), Post: []byte("zz"), Off: 0}).Apply(w); err == nil ||
		!strings.Contains(err.Error(), "no longer in the file") {
		t.Fatalf("missing post error = %v", err)
	}
	if err := (Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("X"), Off: 1}).Apply(w); err == nil ||
		!strings.Contains(err.Error(), "no locatable bytes") {
		t.Fatalf("empty post error = %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Fatalf("file changed after the rejection: %q", got)
	}
}
