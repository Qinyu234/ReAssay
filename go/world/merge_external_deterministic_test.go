package world

import (
	"reflect"
	"testing"
)

func TestMergeExternalIsDeterministic(t *testing.T) {
	w := tempWorld(t)
	for path, content := range map[string]string{
		"old1.txt": "one\n",
		"old2.txt": "two\n",
		"edit.txt": "before\n",
		"z.txt":    "gone\n",
	} {
		if err := w.WriteBytes(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("old1.txt", "new1.txt"); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("old2.txt", "new2.txt"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("edit.txt", []byte("after\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("added.txt", []byte("added\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Remove("z.txt"); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	first, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	second, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("two reconciliation runs disagree:\nfirst  %+v\nsecond %+v", first, second)
	}
}
