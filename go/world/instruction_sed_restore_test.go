package world

import "testing"

func TestSedRestoreIsContentAnchored(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a\nb\nc\n")); err != nil {
		t.Fatal(err)
	}
	edit := Op{Kind: KindSedSubst, Path: "a.txt", From: 2, To: 2, Content: []byte("X\n")}
	inverse, err := edit.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := edit.Apply(w); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("a\nN\nX\nc\n")); err != nil {
		t.Fatal(err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("inverse: %v", err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\nN\nb\nc\n"; got != want {
		t.Fatalf("restore landed on the wrong lines:\ngot  %q\nwant %q", got, want)
	}
}
