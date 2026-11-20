package world

import (
	"reflect"
	"sort"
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

	if err := w.WriteBytes("a.txt", []byte("A")); err != nil { // changed
		t.Fatal(err)
	}
	if err := w.WriteBytes("c.txt", []byte("c")); err != nil { // added
		t.Fatal(err)
	}
	if err := w.Hide("b.txt"); err != nil { // removed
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

// MergeExternal 把外部程序的改动补成指令对；撤销之后世界回到跑之前。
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

	// 模拟一个外部程序：新建 new.txt、改 edit.txt、删 gone.txt。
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

	// 逆元按相反顺序做一遍。
	for index := len(pairs) - 1; index >= 0; index-- {
		if err := pairs[index].Inverse.Apply(w); err != nil {
			t.Fatalf("undo %s: %v", pairs[index].Forward.Path, err)
		}
	}
	state, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(state))
	for path, content := range state {
		got = append(got, path+"="+string(content))
	}
	sort.Strings(got)
	want := []string{"edit.txt=old", "gone.txt=gone", "keep.txt=keep"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("state = %v, want %v", got, want)
	}
}
