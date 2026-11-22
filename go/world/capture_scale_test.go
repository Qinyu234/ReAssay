package world

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

const (
	defaultScaleFiles = 2000
	largeScaleFiles   = 20000
)

var scaleBody = bytes.Repeat([]byte("func scale() int { return 1 } // 前像\n"), 32)

func scalePath(index int) string {
	return fmt.Sprintf("dir-%02d/file-%05d.txt", index%100, index)
}

func scaleContent(index int) []byte {
	content := []byte(fmt.Sprintf("// file %05d\n", index))
	return append(content, scaleBody...)
}

func buildScaleWorld(t *testing.T, w *World, count int, shared []byte) {
	t.Helper()
	root := w.Root()
	for dir := 0; dir < 100; dir++ {
		if err := os.MkdirAll(filepath.Join(root, fmt.Sprintf("dir-%02d", dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for index := 0; index < count; index++ {
		path := filepath.Join(root, filepath.FromSlash(scalePath(index)))
		if err := os.WriteFile(path, scaleContent(index), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if shared != nil {
		if err := os.WriteFile(filepath.Join(root, "shared.txt"), shared, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCaptureScale(t *testing.T) {
	if testing.Short() {
		t.Skip("规模测试在 -short 下跳过")
	}
	captureAtScale(t, defaultScaleFiles)
}

func TestCaptureLargeWorld(t *testing.T) {
	if testing.Short() {
		t.Skip("规模测试在 -short 下跳过")
	}
	if os.Getenv("REASSAY_SCALE") == "" {
		t.Skip("设 REASSAY_SCALE=1 才跑两万文件的大世界")
	}
	captureAtScale(t, largeScaleFiles)
}

func captureAtScale(t *testing.T, count int) {
	t.Helper()
	shared := []byte("和单文件世界共享的字节\n")

	single := tempWorld(t)
	if err := single.WriteBytes("shared.txt", shared); err != nil {
		t.Fatal(err)
	}
	one, err := single.Capture()
	if err != nil {
		t.Fatal(err)
	}

	w := tempWorld(t)
	buildScaleWorld(t, w, count, shared)
	t.Cleanup(func() {
		if err := removeParallel(w.Root()); err != nil {
			t.Logf("并行清理规模世界失败（留给 TempDir 再删）：%v", err)
		}
	})

	start := time.Now()
	snapshot, err := w.Capture()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}

	if want := count + 1; len(snapshot.Files) != want {
		t.Fatalf("快照有 %d 个文件，want %d", len(snapshot.Files), want)
	}
	var rawTotal int64
	for index := 0; index < count; index++ {
		path := scalePath(index)
		content := scaleContent(index)
		rawTotal += int64(len(content))
		digest, ok := snapshot.Files[path]
		if !ok {
			t.Fatalf("快照漏掉了 %s", path)
		}
		if want := digestOf(content); digest != want {
			t.Fatalf("%s 的 digest = %s, want %s", path, digest, want)
		}
	}
	rawTotal += int64(len(shared))
	if digest, ok := snapshot.Files["shared.txt"]; !ok || digest != digestOf(shared) {
		t.Fatalf("shared.txt = %q ok=%v, want %s", digest, ok, digestOf(shared))
	}
	if one.Files["shared.txt"] != snapshot.Files["shared.txt"] {
		t.Fatalf("同一个文件摘要不同：单文件世界 %s，多文件世界 %s",
			one.Files["shared.txt"], snapshot.Files["shared.txt"])
	}

	storedTotal := blobBytes(t, w)
	t.Logf("%d 个文件的 Capture 耗时 %v（平均 %v/文件）", len(snapshot.Files), elapsed, elapsed/time.Duration(len(snapshot.Files)))
	t.Logf("原始字节 %d，对象库落盘 %d，压缩比 %.3f", rawTotal, storedTotal, float64(storedTotal)/float64(rawTotal))
}

func blobBytes(t *testing.T, w *World) int64 {
	t.Helper()
	var total int64
	err := filepath.WalkDir(filepath.Join(w.objects.root, "blobs"), func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

func removeParallel(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	errs := make(chan error, len(entries))
	var group sync.WaitGroup
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			group.Add(1)
			go func() {
				defer group.Done()
				errs <- removeParallel(path)
			}()
			continue
		}
		errs <- os.Remove(path)
	}
	group.Wait()
	close(errs)
	for removalErr := range errs {
		if removalErr != nil {
			return removalErr
		}
	}
	return os.Remove(root)
}
