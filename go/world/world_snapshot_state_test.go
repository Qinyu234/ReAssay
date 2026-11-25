package world

import (
	"reflect"
	"testing"
)

func TestSnapshotIsTheWholeVisibleWorld(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("z.bin", []byte{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a/b.txt", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	files, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("snapshot = %v", files)
	}
	if !reflect.DeepEqual(files["z.bin"], []byte{1, 2}) || string(files["a/b.txt"]) != "hello" {
		t.Fatalf("snapshot = %v", files)
	}
}

func TestObjectsDedupe(t *testing.T) {
	w := tempWorld(t)
	a, err := w.objects.put([]byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := w.objects.put([]byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("digests differ: %s %s", a, b)
	}
	got, ok, err := w.objects.get(a)
	if err != nil || !ok || string(got) != "same" {
		t.Fatalf("get = %q %v %v", got, ok, err)
	}
}
