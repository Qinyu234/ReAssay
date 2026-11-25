package world

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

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
		t.Fatal("test precondition failed: this payload was not compressed")
	}
	stored[len(stored)-1] ^= 0xff
	if err := os.WriteFile(path, stored, 0o644); err != nil {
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
