package world

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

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
		t.Fatalf("legacy-format blob cannot be read back: got=%q ok=%v err=%v", got, ok, err)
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
		t.Fatalf("legacy-format blob starting with the magic cannot be read back: got=%q ok=%v err=%v", got, ok, err)
	}
}
