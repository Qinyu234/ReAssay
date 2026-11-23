package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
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

func TestWriteBytesAtomicallyReplaces(t *testing.T) {
	w := tempWorld(t)
	first := strings.Repeat("A", 128*1024)
	second := strings.Repeat("B", 128*1024)
	if err := w.WriteBytes("big.txt", []byte(first)); err != nil {
		t.Fatal(err)
	}

	errs := make(chan error, 1)
	go func() {
		for round := 0; round < 60; round++ {
			content := first
			if round%2 == 1 {
				content = second
			}
			if err := w.WriteBytes("big.txt", []byte(content)); err != nil {
				errs <- err
				return
			}
		}
		errs <- nil
	}()

	for {
		select {
		case err := <-errs:
			if err != nil {
				t.Fatal(err)
			}
			var final []byte
			for attempt := 0; attempt < 20; attempt++ {
				final, err = w.ReadBytes("big.txt")
				if err == nil {
					break
				}
				time.Sleep(2 * time.Millisecond)
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(final) != second {
				t.Fatalf("最后一次写入后内容长度 %d，期望完整的新内容", len(final))
			}
			leftovers, err := filepath.Glob(filepath.Join(w.Root(), ".reassay-write-*"))
			if err != nil {
				t.Fatal(err)
			}
			if len(leftovers) != 0 {
				t.Fatalf("写完后留下临时文件：%v", leftovers)
			}
			return
		default:
		}
		content, err := w.ReadBytes("big.txt")
		if err != nil {
			time.Sleep(time.Millisecond)
			continue
		}
		if string(content) != first && string(content) != second {
			t.Fatalf("读到撕裂内容：长度 %d", len(content))
		}
		time.Sleep(200 * time.Microsecond)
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

func TestResolveMissingParentReportsNotExist(t *testing.T) {
	w := tempWorld(t)
	if _, err := w.resolve("a/b.txt", false); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("resolve = %v，应当是 fs.ErrNotExist", err)
	}
	if _, err := w.resolve("a", false); err != nil {
		t.Fatalf("最后一段不该报错：%v", err)
	}
}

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
	if err := w.Rename("a.txt", "b.txt"); !errors.Is(err, ErrRenameTargetExists) {
		t.Fatalf("mv onto existing target = %v, want ErrRenameTargetExists", err)
	}
}

func TestMvRefusesDirectoryTarget(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := w.CreateDir("d"); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("a.txt", "d"); !errors.Is(err, ErrRenameTargetExists) {
		t.Fatalf("mv onto directory = %v, want ErrRenameTargetExists", err)
	}
	if got, err := w.Read("a.txt"); err != nil || got != "a" {
		t.Fatalf("source after failed mv = %q, %v", got, err)
	}
}

func TestRenameChangesOnlyCase(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("a.txt", "A.TXT"); err != nil {
		t.Fatalf("case-only rename: %v", err)
	}
	if got, err := w.Read("A.TXT"); err != nil || got != "hello" {
		t.Fatalf("Read(A.TXT) = %q, %v", got, err)
	}
	entries, err := os.ReadDir(w.Root())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	if !reflect.DeepEqual(names, []string{"A.TXT"}) {
		t.Fatalf("root entries = %v, want [A.TXT]", names)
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
