package world

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRmUndoRejectsTamperedHiddenPreImage(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRm, Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pair.Inverse.Pre, func() []byte { sum := sha256.Sum256([]byte("original\n")); return sum[:] }()) {
		t.Fatalf("rm inverse pre = %x, want sha256(original)", pair.Inverse.Pre)
	}
	if _, err := chain.Append("rm a.txt", []Pair{pair}); err != nil {
		t.Fatal(err)
	}

	hidden := filepath.Join(w.State(), "hidden", "a.txt")
	if err := os.WriteFile(hidden, []byte("attacker-bytes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := chain.Undo(w); err == nil {
		t.Fatal("undo accepted a tampered hidden pre-image")
	} else if !errors.Is(err, ErrHiddenDigestMismatch) {
		t.Fatalf("undo error = %v, want ErrHiddenDigestMismatch", err)
	}

	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("rm_undo wrote the discarded bytes back into the world")
	}
	got, err := os.ReadFile(hidden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "attacker-bytes\n" {
		t.Fatalf("hidden bytes changed: %q", got)
	}
	if records, err := chain.Records(); err != nil || len(records) != 1 {
		t.Fatalf("chain should still have 1 record: %d, %v", len(records), err)
	}
}
