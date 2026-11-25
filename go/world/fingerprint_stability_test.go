package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintIsStable(t *testing.T) {
	w := tempWorld(t)
	baselineState(t, w)

	first := fingerprintNow(t, w)
	if _, err := w.List(); err != nil {
		t.Fatal(err)
	}
	second := fingerprintNow(t, w)
	if first != second {
		t.Fatalf("two scans disagree: %s != %s", first, second)
	}
}

func TestFingerprintFailsWhenStateIsGone(t *testing.T) {
	w := tempWorld(t)
	if err := os.RemoveAll(w.State()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Fingerprint(); err == nil {
		t.Fatal("state directory removed but Fingerprint succeeded")
	}
}

func TestFingerprintSeesEmptyDirectory(t *testing.T) {
	w := tempWorld(t)
	baselineState(t, w)
	empty := filepath.Join(w.State(), "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	before := fingerprintNow(t, w)
	if err := os.Remove(empty); err != nil {
		t.Fatal(err)
	}
	if after := fingerprintNow(t, w); after == before {
		t.Fatal("fingerprint unchanged after removing an empty directory")
	}
}
