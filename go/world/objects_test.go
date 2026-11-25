package world

import (
	"bytes"
	"errors"
	"os"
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
		t.Fatalf("get = (%q, %v, %v), want ErrBlobCorrupt", got, ok, err)
	}
	if ok || got != nil {
		t.Fatalf("tampered bytes should not be returned: %q", got)
	}
}

func TestObjectStoreZstdRoundTrip(t *testing.T) {
	w := tempWorld(t)
	raw := bytes.Repeat([]byte("before-image object store reversible bash 0123456789\n"), 512)
	digest, err := w.objects.put(raw)
	if err != nil {
		t.Fatal(err)
	}

	stored, err := os.ReadFile(w.objects.blobPath(digest))
	if err != nil {
		t.Fatal(err)
	}
	if !hasZstdMagic(stored) {
		t.Fatalf("compressible large text should be stored as a zstd frame, but it starts with %x", stored[:min(4, len(stored))])
	}
	if len(stored) >= len(raw) {
		t.Fatalf("zstd frame is %d bytes, not smaller than the original %d bytes", len(stored), len(raw))
	}

	got, ok, err := w.objects.get(digest)
	if err != nil || !ok {
		t.Fatalf("get = (%q, %v, %v)", got, ok, err)
	}
	if !bytes.Equal(got, raw) {
		t.Fatalf("bytes changed after round trip: %d -> %d bytes", len(raw), len(got))
	}
}
