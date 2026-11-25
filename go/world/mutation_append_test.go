package world

import "testing"

func TestRedirectAppendOntoEmptyFile(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("empty.txt", nil); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindRedirectAppend, Path: "empty.txt", Content: []byte("first\n")}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply: %v", err)
	}
	got, err := w.ReadBytes("empty.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "first\n" {
		t.Fatalf("append to an empty file = %q, want %q", got, "first\n")
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	got, err = w.ReadBytes("empty.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("after undoing append = %q, want an empty file", got)
	}
}
