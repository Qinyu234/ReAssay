package world

import (
	"reflect"
	"testing"
)

func TestMergeExternalDeletesDeepPathsFirst(t *testing.T) {
	w := tempWorld(t)
	for path, content := range map[string]string{
		"a/b/c.txt": "c",
		"a/d.txt":   "d",
		"top.txt":   "t",
	} {
		if err := w.WriteBytes(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"top.txt", "a/d.txt", "a/b/c.txt"} {
		if err := w.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, pair := range pairs {
		got = append(got, pair.Forward.Path)
	}
	want := []string{"a/b/c.txt", "a/d.txt", "top.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("removal order = %v, want %v", got, want)
	}
}
