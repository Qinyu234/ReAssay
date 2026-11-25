package kernel

import (
	"errors"
	"testing"
)

func TestWriteFileConflict(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), ""); err != nil {
		t.Fatalf("initial save: %v", err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("an existing file with an empty base should conflict, got %v", err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("stale"))); !errors.Is(err, ErrConflict) {
		t.Fatalf("a stale base should conflict, got %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "v1" {
		t.Fatalf("content was modified after the conflict: %q", got)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("v1"))); err != nil {
		t.Fatalf("the correct base should succeed: %v", err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("two successful saves should produce two records, actual %d", len(records))
	}
}
