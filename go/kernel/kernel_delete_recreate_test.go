package kernel

import (
	"errors"
	"io/fs"
	"testing"

	"reassay/world"
)

func TestSaveRecreatesDeletedPath(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("old"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.DeleteFile(Meta{Actor: ActorHuman}, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("new"), ""); err != nil {
		t.Fatalf("recreate after deletion: %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "new" {
		t.Fatalf("content after recreation = %q", got)
	}
	if k.World().IsHidden("a.txt") {
		t.Fatal("still in the hidden area after recreation")
	}
}

func TestDeleteFileRejectsMissingAndDirectory(t *testing.T) {
	k := openK(t)
	if _, err := k.DeleteFile(Meta{Actor: ActorHuman}, "missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a missing file should report not-exist, got %v", err)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindMkdir, Path: "dir"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := k.DeleteFile(Meta{Actor: ActorHuman}, "dir"); !errors.Is(err, world.ErrNotRegular) {
		t.Fatalf("a directory should be rejected, got %v", err)
	}
}
