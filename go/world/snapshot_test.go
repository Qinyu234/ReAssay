package world

import (
	"reflect"
	"testing"
)

func TestCaptureAndCompare(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("b.txt", []byte("b")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	if err := w.WriteBytes("a.txt", []byte("A")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("c.txt", []byte("c")); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("b.txt"); err != nil {
		t.Fatal(err)
	}

	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	diff := Compare(before, after)
	if !reflect.DeepEqual(diff.Added, []string{"c.txt"}) {
		t.Fatalf("added = %v", diff.Added)
	}
	if !reflect.DeepEqual(diff.Changed, []string{"a.txt"}) {
		t.Fatalf("changed = %v", diff.Changed)
	}
	if !reflect.DeepEqual(diff.Removed, []string{"b.txt"}) {
		t.Fatalf("removed = %v", diff.Removed)
	}
}
