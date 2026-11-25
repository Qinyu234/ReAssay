package world

import "testing"

func TestWriteClearsHiddenMarker(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("a.txt"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("new")); err != nil {
		t.Fatal(err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got != "new" {
		t.Fatalf("read = %q", got)
	}
	if err := w.Unhide("a.txt"); err != nil {
		t.Fatal(err)
	}
	got, _ = w.Read("a.txt")
	if got != "new" {
		t.Fatalf("unhide resurrected old bytes: %q", got)
	}
}
