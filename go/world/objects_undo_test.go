package world

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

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
	if err := w.WriteBytes("p", []byte("NEW\n")); err != nil {
		t.Fatal(err)
	}
	digest := hex.EncodeToString(inverse.Pre)
	if err := os.WriteFile(w.objects.blobPath(digest), []byte("forged\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := inverse.Apply(w); !errors.Is(err, (ErrBlobCorrupt{Digest: digest})) {
		t.Fatalf("undo = %v, want ErrBlobCorrupt", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "NEW\n" {
		t.Fatalf("a failed undo should not change the world: p = %q", got)
	}
}
