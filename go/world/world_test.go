package world

import (
	"errors"
	"io/fs"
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

// 父目录缺失时 resolve(..., false) 必须给出 fs.ErrNotExist，而不是空路径。
//
// 踩过的坑：case 分支里用 := 重新声明了 err，把它遮蔽成 directoryNames 的
// nil，于是返回 ("", nil)。调用方拿到空路径，后续 os 调用要么报一个无关的
// 错，要么（Unhide）落进「没有标记」的分支静默成功。
func TestResolveMissingParentReportsNotExist(t *testing.T) {
	w := tempWorld(t)
	if _, err := w.resolve("a/b.txt", false); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("resolve = %v，应当是 fs.ErrNotExist", err)
	}
	// 最后一段本来就可以不存在。
	if _, err := w.resolve("a", false); err != nil {
		t.Fatalf("最后一段不该报错：%v", err)
	}
}

// rmdir 一个普通文件必须是错误：os.Remove 对文件一样成功，逆元却是 mkdir，
// 会造出「撤销成功但类型全错」。
func TestRmdirRefusesRegularFile(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("f.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveDir("f.txt"); err == nil {
		t.Fatal("rmdir 删掉了普通文件")
	}
	got, err := w.Read("f.txt")
	if err != nil || got != "x" {
		t.Fatalf("文件被动过：%q, %v", got, err)
	}
}

// mv 的目标父目录必须已存在：bash 不建目录，代建出来的目录不进链，
// 撤销后仍留在世界上。
func TestRenameNeedsExistingParent(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("src", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("src", "a/dst"); err == nil {
		t.Fatal("Rename 在目标父目录缺失时成功了")
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("Rename 建出了父目录 a/")
	}
	if got, err := w.Read("src"); err != nil || got != "x" {
		t.Fatalf("源文件被动过：%q, %v", got, err)
	}
	// 父目录在时仍然能改名。
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("src", "a/dst"); err != nil {
		t.Fatalf("父目录存在时 Rename 失败：%v", err)
	}
	if got, err := w.Read("a/dst"); err != nil || got != "x" {
		t.Fatalf("a/dst = %q, %v", got, err)
	}
}

// 撤销 rm 也要父目录已存在：Unhide 不能替它建目录，否则目录不入链。
func TestUnhideNeedsExistingParent(t *testing.T) {
	w := tempWorld(t)
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a/f", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Hide("a/f"); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Unhide("a/f"); err == nil {
		t.Fatal("Unhide 在父目录缺失时成功了")
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("Unhide 建出了父目录 a/")
	}
	// 父目录由链上的 mkdir 逆元恢复之后再 Unhide，功能不能丢。
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Unhide("a/f"); err != nil {
		t.Fatalf("父目录存在时 Unhide 失败：%v", err)
	}
	if got, err := w.Read("a/f"); err != nil || got != "x" {
		t.Fatalf("a/f = %q, %v", got, err)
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
