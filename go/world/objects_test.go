package world

import (
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

// 对象库读的时候必须重算摘要：内容寻址不是"文件名信任"。
func TestObjectStoreRejectsTamperedBlob(t *testing.T) {
	w := tempWorld(t)
	digest, err := w.objects.put([]byte("original\n"))
	if err != nil {
		t.Fatal(err)
	}
	// 直接改 blob：名字没变，内容变了。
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

// 撤销走对象库时同样校验：改过 blob 的撤销必须是错误，而不是写回伪造字节。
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
	// 踩掉隐藏标记，逼撤销走对象库。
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
