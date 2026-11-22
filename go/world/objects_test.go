package world

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestObjectStoreRejectsTamperedBlob(t *testing.T) {
	w := tempWorld(t)
	digest, err := w.objects.put([]byte("original\n"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.objects.blobPath(digest), []byte("forged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok, err := w.objects.get(digest)
	if !errors.Is(err, (ErrBlobCorrupt{Digest: digest})) {
		t.Fatalf("get = (%q, %v, %v)，应当报 ErrBlobCorrupt", got, ok, err)
	}
	if ok || got != nil {
		t.Fatalf("被篡改的字节不该被返回：%q", got)
	}
}

func TestObjectStoreZstdRoundTrip(t *testing.T) {
	w := tempWorld(t)
	raw := bytes.Repeat([]byte("前像对象库 reversible bash 0123456789\n"), 512)
	digest, err := w.objects.put(raw)
	if err != nil {
		t.Fatal(err)
	}

	stored, err := os.ReadFile(w.objects.blobPath(digest))
	if err != nil {
		t.Fatal(err)
	}
	if !hasZstdMagic(stored) {
		t.Fatalf("可压缩的大文本应当存成 zstd 帧，实际开头是 %x", stored[:min(4, len(stored))])
	}
	if len(stored) >= len(raw) {
		t.Fatalf("zstd 帧 %d 字节，没有比原始 %d 字节小", len(stored), len(raw))
	}

	got, ok, err := w.objects.get(digest)
	if err != nil || !ok {
		t.Fatalf("get = (%q, %v, %v)", got, ok, err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatalf("往返后字节变了：%d -> %d 字节", len(raw), len(got))
	}
}

func TestObjectStoreKeepsIncompressibleRaw(t *testing.T) {
	w := tempWorld(t)
	random := make([]byte, 4096)
	if _, err := rand.Read(random); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string][]byte{
		"tiny":           []byte("x"),
		"incompressible": random,
	} {
		t.Run(name, func(t *testing.T) {
			digest, err := w.objects.put(raw)
			if err != nil {
				t.Fatal(err)
			}
			if want := digestOf(raw); digest != want {
				t.Fatalf("digest = %s, want 原始字节的 %s", digest, want)
			}
			stored, err := os.ReadFile(w.objects.blobPath(digest))
			if err != nil {
				t.Fatal(err)
			}
			if hasZstdMagic(stored) {
				t.Fatal("压缩不占优的载荷不该存成 zstd 帧")
			}
			if !bytes.Equal(stored, raw) {
				t.Fatalf("磁盘上不是原始字节：%d -> %d 字节", len(raw), len(stored))
			}
		})
	}
}

func TestObjectStoreRejectsTamperedZstdFrame(t *testing.T) {
	w := tempWorld(t)
	raw := bytes.Repeat([]byte("tamper me\n"), 1024)
	digest, err := w.objects.put(raw)
	if err != nil {
		t.Fatal(err)
	}
	path := w.objects.blobPath(digest)
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !hasZstdMagic(stored) {
		t.Fatal("测试前提不成立：这份载荷没有被压缩")
	}
	stored[len(stored)-1] ^= 0xff
	if err := os.WriteFile(path, stored, 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok, err := w.objects.get(digest)
	if !errors.Is(err, (ErrBlobCorrupt{Digest: digest})) {
		t.Fatalf("get = (%q, %v, %v)，应当报 ErrBlobCorrupt", got, ok, err)
	}
	if ok || got != nil {
		t.Fatalf("被篡改的字节不该被返回：%q", got)
	}
}

func TestObjectStoreReadsLegacyRawBlob(t *testing.T) {
	w := tempWorld(t)
	raw := []byte("legacy pre-image\n")
	digest := digestOf(raw)
	path := w.objects.blobPath(digest)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	got, ok, err := w.objects.get(digest)
	if err != nil || !ok || !bytes.Equal(got, raw) {
		t.Fatalf("旧格式 blob 读不回来：got=%q ok=%v err=%v", got, ok, err)
	}
}

func TestObjectStoreReadsLegacyRawBlobWithMagicPrefix(t *testing.T) {
	w := tempWorld(t)
	raw := append(append([]byte{}, zstdMagic[:]...), []byte("this is not a zstd frame")...)
	digest := digestOf(raw)
	path := w.objects.blobPath(digest)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	got, ok, err := w.objects.get(digest)
	if err != nil || !ok || !bytes.Equal(got, raw) {
		t.Fatalf("以 magic 开头的旧格式 blob 读不回来：got=%q ok=%v err=%v", got, ok, err)
	}
}

func TestObjectStoreMissingBlob(t *testing.T) {
	w := tempWorld(t)
	digest := digestOf([]byte("never stored"))
	got, ok, err := w.objects.get(digest)
	var missing ErrNoBlob
	if !errors.As(err, &missing) {
		t.Fatalf("get = (%q, %v, %v)，应当报 ErrNoBlob", got, ok, err)
	}
	if ok || got != nil {
		t.Fatalf("不存在的 blob 不该被返回：%q", got)
	}
}

func TestObjectStoreConcurrentPutSameContent(t *testing.T) {
	w := tempWorld(t)
	raw := bytes.Repeat([]byte("并发写入同一份前像\n"), 1024)

	const writers = 8
	type outcome struct {
		digest string
		err    error
	}
	done := make(chan outcome, writers)
	var group sync.WaitGroup
	for writer := 0; writer < writers; writer++ {
		group.Add(1)
		go func() {
			defer group.Done()
			digest, err := w.objects.put(raw)
			done <- outcome{digest: digest, err: err}
		}()
	}
	group.Wait()
	close(done)

	want := digestOf(raw)
	for item := range done {
		if item.err != nil {
			t.Fatalf("并发 put 出错：%v", item.err)
		}
		if item.digest != want {
			t.Fatalf("digest = %s, want %s", item.digest, want)
		}
	}

	entries, err := os.ReadDir(filepath.Dir(w.objects.blobPath(want)))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != want[2:] {
		names := make([]string, 0, len(entries))
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("blob 目录 = %v, want 只有一个 %s", names, want[2:])
	}

	got, ok, err := w.objects.get(want)
	if err != nil || !ok || !bytes.Equal(got, raw) {
		t.Fatalf("并发 put 之后读不回来：ok=%v err=%v", ok, err)
	}
}

func TestUndoRefusesTamperedPreImage(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	rm := Op{Kind: KindRm, Path: "p"}
	inverse, err := rm.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := rm.Apply(w); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("NEW\n")); err != nil {
		t.Fatal(err)
	}
	digest := hex.EncodeToString(inverse.Pre)
	if err := os.WriteFile(w.objects.blobPath(digest), []byte("forged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := inverse.Apply(w); !errors.Is(err, (ErrBlobCorrupt{Digest: digest})) {
		t.Fatalf("撤销 = %v，应当报 ErrBlobCorrupt", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "NEW\n" {
		t.Fatalf("失败的撤销不该动世界：p = %q", got)
	}
}
