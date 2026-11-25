package world

import (
	"errors"
	"io/fs"
	"testing"
)

func TestCaseMismatchIsRejected(t *testing.T) {
	w := tempWorld(t)
	if !caseInsensitiveFS(t, w.Root()) {
		t.Skip("filesystem is case-sensitive; case-collision attack does not apply")
	}
	if err := w.WriteBytes("Case/A.txt", []byte("original")); err != nil {
		t.Fatal(err)
	}

	if _, err := w.Read("case/A.txt"); !errors.Is(err, fs.ErrNotExist) || !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("Read(case/A.txt) = %v, want ErrNotExist + ErrCaseCollision", err)
	}
	if _, err := w.Read("Case/a.txt"); !errors.Is(err, fs.ErrNotExist) || !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("Read(Case/a.txt) = %v, want ErrNotExist + ErrCaseCollision", err)
	}
	if ok, err := w.ExistsFile("case/A.txt"); err != nil || ok {
		t.Fatalf("ExistsFile(case/A.txt) = %v, %v; want false, nil", ok, err)
	}

	if err := w.WriteBytes("case/A.txt", []byte("pwn")); !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("WriteBytes(case/A.txt) = %v, want ErrCaseCollision", err)
	}
	if err := w.WriteBytes("case/new.txt", []byte("pwn")); !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("WriteBytes(case/new.txt) = %v, want ErrCaseCollision", err)
	}
	if err := w.CreateDir("case"); !errors.Is(err, ErrCaseCollision) {
		t.Fatalf("CreateDir(case) = %v, want ErrCaseCollision", err)
	}
	if exactEntry(t, w.Root(), "case") {
		t.Fatal("a second directory differing only by case was created")
	}
	if got, err := w.Read("Case/A.txt"); err != nil || got != "original" {
		t.Fatalf("Read(Case/A.txt) = %q, %v", got, err)
	}
	if err := w.WriteBytes("Case/B.txt", []byte("b")); err != nil {
		t.Fatalf("WriteBytes(Case/B.txt): %v", err)
	}
	if err := w.CreateDir("Case/Sub"); err != nil {
		t.Fatalf("CreateDir(Case/Sub): %v", err)
	}
	if err := w.Rename("Case/B.txt", "Case/C.txt"); err != nil {
		t.Fatalf("Rename exact case: %v", err)
	}
}
