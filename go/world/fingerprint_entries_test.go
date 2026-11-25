package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintDistinguishesEmptyDirFromEmptyFile(t *testing.T) {
	w := tempWorld(t)
	path := filepath.Join(w.State(), "slot")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	asDir := fingerprintNow(t, w)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	asFile := fingerprintNow(t, w)
	if asDir == asFile {
		t.Fatal("an empty directory and an empty file have the same fingerprint")
	}
}

func TestScanFingerprintPathsAreSlashNormalized(t *testing.T) {
	w := tempWorld(t)
	writeState(t, w, "hidden/deep/a.txt", "x")
	fingerprint, err := w.ScanFingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := fingerprint.Paths["hidden/deep/a.txt"]; !ok {
		t.Fatalf("paths are not normalized with /: %v", fingerprint.Paths)
	}
	if _, ok := fingerprint.Paths["hidden/deep/"]; !ok {
		t.Fatalf("directory entries are missing from the fingerprint: %v", fingerprint.Paths)
	}
}
