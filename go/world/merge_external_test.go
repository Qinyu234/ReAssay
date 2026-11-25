package world

import (
	"reflect"
	"testing"
)

func TestMergeExternalDoesNotRewriteFiles(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("aaa")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("b.txt", []byte("bbb")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("aaaX")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("c.txt", []byte("ccc")); err != nil {
		t.Fatal(err)
	}
	if err := w.Remove("b.txt"); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	diskBefore, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.MergeExternal(before, after); err != nil {
		t.Fatal(err)
	}
	diskAfter, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(diskBefore, diskAfter) {
		t.Fatalf("reconciliation touched the disk:\nbefore %v\nafter  %v", keys(diskBefore), keys(diskAfter))
	}
}
