package filesystem

import (
	"errors"
	"testing"

	"github.com/Qinyu234/ReAssay/internal/kernel/file"
)

func TestCanonicalPathRejects(t *testing.T) {
	bad := []string{"", "/x", `a\b`, "a/../b", "a/./b", "a//b", ".git/config", ".env", ".reassay/x", "x/.git", "CON", "NUL.txt", "x/", "x ", "x.", "x:y", "a/.."}
	for _, p := range bad {
		if _, err := CleanPath(p); err == nil {
			t.Fatalf("expected invalid %q", p)
		}
	}
	good := []string{"a", "a/b", "src/lib.rs", ".gitignore", ".github/x"}
	for _, p := range good {
		if _, err := CleanPath(p); err != nil {
			t.Fatalf("expected valid %q err=%v", p, err)
		}
	}
}

func TestBindPreconditionAndAppendOnly(t *testing.T) {
	fs := NewFS()
	root := "snap-0"
	f := file.New([]byte("hello"))
	snap, err := fs.Bind(root, "a.txt", file.EmptyBlobSHA256, f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Bind(snap.ID, "a.txt", file.EmptyBlobSHA256, file.New([]byte("x"))); !errors.Is(err, ErrPreconditionFailed) {
		t.Fatalf("expected precondition got %v", err)
	}
	before := len(fs.TxLog)
	if _, err := fs.Read(snap.ID, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if len(fs.TxLog) != before {
		t.Fatalf("read mutated append-only log")
	}
	got, err := fs.Read(snap.ID, "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Data) != "hello" {
		t.Fatalf("bad read %q", string(got.Data))
	}
}

func TestRmRestoreMvDirs(t *testing.T) {
	fs := NewFS()
	s1, err := fs.Bind("snap-0", "a.txt", file.EmptyBlobSHA256, file.New([]byte("A")))
	if err != nil {
		t.Fatal(err)
	}
	sha, _, _ := fs.Resolve(s1.ID, "a.txt")
	s2, err := fs.Rm(s1.ID, "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := fs.Resolve(s2.ID, "a.txt"); ok {
		t.Fatalf("rm did not unbind")
	}
	if _, err := fs.RmRestore(s2.ID, "a.txt", sha); err != nil {
		t.Fatal(err)
	}
	s3, err := fs.Mkdir("snap-0", "d")
	if err != nil {
		t.Fatal(err)
	}
	s4, err := fs.Bind(s3.ID, "d/a.txt", file.EmptyBlobSHA256, file.New([]byte("A")))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Rmdir(s4.ID, "d"); !errors.Is(err, ErrNotEmpty) {
		t.Fatalf("expected not empty got %v", err)
	}
	s5, err := fs.Mv(s4.ID, "d/a.txt", "b.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Mv(s5.ID, "b.txt", "b.txt"); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("mv should not clobber got %v", err)
	}
}

func TestCheckoutCopyAdoptWinnerAndTreeDiff(t *testing.T) {
	fs := NewFS()
	s1, err := fs.Bind("snap-0", "a.txt", file.EmptyBlobSHA256, file.New([]byte("A")))
	if err != nil {
		t.Fatal(err)
	}
	base := s1.ID
	if _, err := fs.CheckoutCopy(base, "child"); err != nil {
		t.Fatal(err)
	}
	if _, err := fs.CheckoutCopy(base, "winner"); err != nil {
		t.Fatal(err)
	}
	child, err := fs.Bind(base, "a.txt", file.New([]byte("A")).BlobSHA256, file.New([]byte("B")))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.AdoptWinnerSnap("child", base, base); err != nil {
		t.Fatal(err)
	}
	_ = child
	diffs, err := fs.TreeDiff(base, base, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 0 {
		t.Fatalf("same snap diff %#v", diffs)
	}
}
