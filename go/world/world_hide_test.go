package world

import (
	"errors"
	"reflect"
	"testing"
)

func TestHideUnhideRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.bin", []byte{0, 1, 255}); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("a.bin"); err != nil {
		t.Fatalf("hide: %v", err)
	}
	if _, err := w.ReadBytes("a.bin"); !errors.Is(err, ErrNotVisible) {
		t.Fatalf("read after hide = %v, want ErrNotVisible", err)
	}
	if ok, _ := w.ExistsFile("a.bin"); ok {
		t.Fatal("hidden file still reported as existing")
	}
	if err := w.Unhide("a.bin"); err != nil {
		t.Fatalf("unhide: %v", err)
	}
	got, err := w.ReadBytes("a.bin")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []byte{0, 1, 255}) {
		t.Fatalf("bytes = %v", got)
	}
}

func TestHideLeavesDirectoryEmpty(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("d/f.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("d/f.txt"); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveDir("d"); err != nil {
		t.Fatalf("rmdir after rm: %v", err)
	}
}
