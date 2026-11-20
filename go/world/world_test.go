package world

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func tempWorld(t *testing.T) *World {
	t.Helper()
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return w
}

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

func TestRejectsParentAndDotPaths(t *testing.T) {
	w := tempWorld(t)
	for _, name := range []string{"../escape.txt", ".hidden", "a/.hidden", "/abs.txt", "C:/x.txt", "a/../../x"} {
		if err := w.WriteBytes(name, []byte("x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
}

func TestRejectsReservedAndStreamNames(t *testing.T) {
	w := tempWorld(t)
	for _, name := range []string{"CON", "con.txt", "COM1.log", "LPT9", "NUL", "aux:stream", "tail.", "tail "} {
		if err := w.WriteBytes(name, []byte("x")); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("WriteBytes(%q) = %v, want ErrInvalidPath", name, err)
		}
	}
}

func TestReadDoesNotCreateMissingParents(t *testing.T) {
	w := tempWorld(t)
	ok, err := w.ExistsFile("missing/deep.txt")
	if err != nil || ok {
		t.Fatalf("ExistsFile = %v, %v", ok, err)
	}
	if _, err := w.Read("missing/deep.txt"); err == nil {
		t.Fatal("read of missing file succeeded")
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("read created parent dir: %v", err)
	}
}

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
		t.Fatalf("read after unhide: %v", err)
	}
	if !reflect.DeepEqual(got, []byte{0, 1, 255}) {
		t.Fatalf("bytes = %v", got)
	}
}

// rm f; rmdir d 必须是可行的两步：隐藏的字节不能继续占着目录。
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

// 路径重新被写出来之后，旧标记必须消失：否则 read/list 继续当它已删除。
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
		t.Fatalf("unhide: %v", err)
	}
	got, _ = w.Read("a.txt")
	if got != "new" {
		t.Fatalf("unhide resurrected old bytes: %q", got)
	}
}

func TestSnapshotIsTheWholeVisibleWorld(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("z.bin", []byte{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a/b.txt", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	files, err := w.Snapshot()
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

func TestMvRefusesExistingTarget(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("b.txt", []byte("b")); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("a.txt", "b.txt"); err == nil {
		t.Fatal("mv onto existing target succeeded")
	}
}

func TestMkdirNeedsParent(t *testing.T) {
	w := tempWorld(t)
	if err := w.CreateDir("a/b"); err == nil {
		t.Fatal("mkdir without parent succeeded")
	}
	if err := w.CreateDir("a"); err != nil {
		t.Fatalf("mkdir a: %v", err)
	}
	if err := w.CreateDir("a/b"); err != nil {
		t.Fatalf("mkdir a/b: %v", err)
	}
}

func TestStateDirIsNotInTheWorld(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	files, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if filepath.ToSlash(f) == StateDir || len(f) >= len(StateDir) && f[:len(StateDir)] == StateDir {
			t.Fatalf("state dir leaked into the world: %v", files)
		}
	}
}

func TestObjectsDedupe(t *testing.T) {
	w := tempWorld(t)
	a, err := w.Objects().Put([]byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := w.Objects().Put([]byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("digests differ: %s %s", a, b)
	}
	got, ok, err := w.Objects().Get(a)
	if err != nil || !ok || string(got) != "same" {
		t.Fatalf("get = %q %v %v", got, ok, err)
	}
}
