package world

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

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
				t.Fatalf("digest = %s, want the raw-byte digest %s", digest, want)
			}
			stored, err := os.ReadFile(w.objects.blobPath(digest))
			if err != nil {
				t.Fatal(err)
			}
			if hasZstdMagic(stored) {
				t.Fatal("payloads that do not compress well should not be stored as zstd frames")
			}
			if !bytes.Equal(stored, raw) {
				t.Fatalf("on-disk bytes are not the raw bytes: %d -> %d bytes", len(stored), len(raw))
			}
		})
	}
}

func TestObjectStoreMissingBlob(t *testing.T) {
	w := tempWorld(t)
	digest := digestOf([]byte("never stored"))
	got, ok, err := w.objects.get(digest)
	var missing ErrNoBlob
	if !errors.As(err, &missing) {
		t.Fatalf("get = (%q, %v, %v), want ErrNoBlob", got, ok, err)
	}
	if ok || got != nil {
		t.Fatalf("a missing blob should not be returned: %q", got)
	}
}
