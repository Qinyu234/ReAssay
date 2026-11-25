package world

import (
	"reflect"
	"testing"
)

func TestMergeExternalRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("keep.txt", []byte("keep")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("edit.txt", []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("gone.txt", []byte("gone")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	if err := w.WriteBytes("new.txt", []byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("edit.txt", []byte("new content")); err != nil {
		t.Fatal(err)
	}
	if err := w.Remove("gone.txt"); err != nil {
		t.Fatal(err)
	}

	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 3 {
		t.Fatalf("pairs = %d, want 3", len(pairs))
	}

	for index := len(pairs) - 1; index >= 0; index-- {
		if err := pairs[index].Inverse.Apply(w); err != nil {
			t.Fatalf("undo %s: %v", pairs[index].Forward.Path, err)
		}
	}
	got := snapshotState(t, w)
	want := []string{"edit.txt=old", "gone.txt=gone", "keep.txt=keep"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state = %v, want %v", got, want)
	}
}
