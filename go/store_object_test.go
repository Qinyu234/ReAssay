package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestPutStoresZstdAndGetReturnsPlaintext(t *testing.T) {
	s := testStore(t)
	plain := []byte("hello reassay object store\n" + string(bytes.Repeat([]byte("x"), 200)))
	id, err := s.Put(plain)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(plain)
	if want := hex.EncodeToString(sum[:]); id != want {
		t.Fatalf("id must be sha256 of plaintext, got %s want %s", id, want)
	}
	raw, err := os.ReadFile(s.ObjectPath(id))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(raw, plain) {
		t.Fatal("on-disk payload must not be the raw plaintext")
	}
	if len(raw) < 4 || !bytes.Equal(raw[:4], zstdMagic) {
		t.Fatalf("on-disk payload must start with zstd magic, got %x", raw[:min(4, len(raw))])
	}
	got, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("Get must return plaintext, got %q", got)
	}
}

func TestGetStillReadsLegacyRawObjects(t *testing.T) {
	s := testStore(t)
	plain := []byte("legacy raw blob\n")
	sum := sha256.Sum256(plain)
	id := hex.EncodeToString(sum[:])
	path := s.ObjectPath(id)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, plain, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("legacy raw objects must still load, got %q", got)
	}
}
