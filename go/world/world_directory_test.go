package world

import "testing"

func TestRmdirRefusesRegularFile(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("f.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveDir("f.txt"); err == nil {
		t.Fatal("rmdir removed a regular file")
	}
	got, err := w.Read("f.txt")
	if err != nil || got != "x" {
		t.Fatalf("file was modified: %q, %v", got, err)
	}
}

func TestRenameNeedsExistingParent(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("src", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("src", "a/dst"); err == nil {
		t.Fatal("Rename succeeded when the destination parent directory is missing")
	}
	if isDir, _ := w.IsDir("a"); isDir {
		t.Fatal("Rename created the parent directory a/")
	}
	if got, err := w.Read("src"); err != nil || got != "x" {
		t.Fatalf("source file was modified: %q, %v", got, err)
	}
	if err := w.CreateDir("a"); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("src", "a/dst"); err != nil {
		t.Fatalf("Rename failed when the parent directory exists: %v", err)
	}
	if got, err := w.Read("a/dst"); err != nil || got != "x" {
		t.Fatalf("a/dst = %q, %v", got, err)
	}
}
