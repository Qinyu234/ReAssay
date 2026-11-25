package world

import (
	"reflect"
	"testing"
)

func TestReadWriteRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a/b.txt", []byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := w.Read("a/b.txt")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got != "hello" {
		t.Fatalf("read = %q", got)
	}
	files, err := w.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if want := []string{"a/b.txt"}; !reflect.DeepEqual(files, want) {
		t.Fatalf("list = %v, want %v", files, want)
	}
}
