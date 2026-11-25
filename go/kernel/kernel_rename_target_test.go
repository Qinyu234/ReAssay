package kernel

import (
	"errors"
	"testing"

	"reassay/world"
)

func TestRenameFileRejectsExistingTarget(t *testing.T) {
	k := openK(t)
	for path, text := range map[string]string{"a.txt": "one", "b.txt": "two"} {
		if _, err := k.WriteFile(Meta{Actor: ActorHuman}, path, []byte(text), ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "b.txt"); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("an existing target should be rejected, got %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "one" {
		t.Fatalf("source content after failure = %q", got)
	}
	if got := mustRead(t, k, "b.txt"); got != "two" {
		t.Fatalf("target content after failure = %q", got)
	}
}

func TestRenameFileRejectsDirectoryTarget(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("hello"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindMkdir, Path: "dir"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "dir"); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("a directory target should be rejected, got %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "hello" {
		t.Fatalf("source content after failure = %q", got)
	}
}
