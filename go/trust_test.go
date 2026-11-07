package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestTrustAnchorBootstrapsOnFreshServer(t *testing.T) {
	root := t.TempDir()
	s, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := os.Stat(filepath.Join(root, trustAnchorName)); err != nil {
		t.Fatalf("trust anchor must be bootstrapped on first open: %v", err)
	}
	reopened, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatalf("reopen must succeed when the anchor matches: %v", err)
	}
	reopened.Close()
}

func TestTrustAnchorDetectsRegistryTamper(t *testing.T) {
	root := t.TempDir()
	s, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Registry.RegisterUser(Manifest{
		ID: "tamper.user@v1", Store: "user", Body: Body{Kind: "atomic"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.Registry.SaveUser(s.RegistryPath); err != nil {
		t.Fatal(err)
	}
	if err := s.refreshTrust(); err != nil {
		t.Fatal(err)
	}
	s.Close()

	// Mimic the v0.6.28 finding: a structurally valid but altered registry.json
	// (here an ID change) must be detected fail-closed, not silently accepted.
	path := filepath.Join(root, "registry.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.Replace(b, []byte("tamper.user@v1"), []byte("tamper.user@v2"), 1)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenServer(root, "", func() int64 { return 1000 }); err == nil {
		t.Fatal("a tampered registry.json must fail closed on load")
	}
}

func TestTrustAnchorVerifyDetectsStaleAnchor(t *testing.T) {
	root := t.TempDir()
	s, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	// Overwrite the anchor with a stale commitment (simulates an attacker who
	// rewrote the state but not the anchor, or vice versa).
	stale := TrustAnchor{RegistryHash: "deadbeef", CheckpointID: "nope", CommittedAt: 1}
	b, err := json.Marshal(stale)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, trustAnchorName), b, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenServer(root, "", func() int64 { return 1000 }); !errors.Is(err, ErrTrustAnchorMismatch) {
		t.Fatalf("a stale anchor must fail closed, got %v", err)
	}
}

func TestTrustAnchorMissingAnchorBootstraps(t *testing.T) {
	root := t.TempDir()
	s, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	// Deleting the anchor (without tampering state) must re-bootstrap: this is
	// the honest same-disk limitation, not a cryptographic guarantee.
	if err := os.Remove(filepath.Join(root, trustAnchorName)); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatalf("a missing anchor on untampered state must re-bootstrap: %v", err)
	}
	reopened.Close()
}
