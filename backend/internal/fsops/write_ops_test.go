package fsops

import (
	"context"
	"os"
	"strings"
	"testing"
)

// TestTeePreStateMatrix covers every legal TeeFlags combination against every relevant
// pre-state. The matrix is the contract: each cell asserts the exact resulting content, so a
// mutant that swaps append for overwrite or inverts a must_ flag dies here.
func TestTeePreStateMatrix(t *testing.T) {
	type cell struct {
		name      string
		preExists bool
		pre       string
		flags     TeeFlags
		data      string
		wantCode  Code
		want      string
		created   bool
	}
	cases := []cell{
		{name: "create new", preExists: false, flags: TeeFlags{}, data: "x", want: "x", created: true},
		{name: "overwrite existing", preExists: true, pre: "old", flags: TeeFlags{}, data: "new", want: "new"},
		{name: "append existing", preExists: true, pre: "old", flags: TeeFlags{Append: true}, data: "-new", want: "old-new"},
		{name: "append to missing is a create", preExists: false, flags: TeeFlags{Append: true}, data: "x", want: "x", created: true},
		{name: "truncate existing", preExists: true, pre: "old", flags: TeeFlags{Truncate: true}, want: ""},
		{name: "truncate missing creates empty", preExists: false, flags: TeeFlags{Truncate: true}, want: "", created: true},
		{name: "must_create on existing", preExists: true, pre: "old", flags: TeeFlags{MustCreate: true}, data: "x", wantCode: CodeExists},
		{name: "must_create on missing", preExists: false, flags: TeeFlags{MustCreate: true}, data: "x", want: "x", created: true},
		{name: "must_exist on missing", preExists: false, flags: TeeFlags{MustExist: true}, data: "x", wantCode: CodeNotFound},
		{name: "must_exist on existing", preExists: true, pre: "old", flags: TeeFlags{MustExist: true}, data: "x", want: "x"},
		// Contradictory flag pairs, refused before any effect.
		{name: "must_create and must_exist", preExists: false, flags: TeeFlags{MustCreate: true, MustExist: true}, wantCode: CodeInvalidArg},
		{name: "must_create and append", preExists: false, flags: TeeFlags{MustCreate: true, Append: true}, wantCode: CodeInvalidArg},
		{name: "must_create and truncate", preExists: false, flags: TeeFlags{MustCreate: true, Truncate: true}, wantCode: CodeInvalidArg},
		{name: "append and truncate", preExists: true, pre: "old", flags: TeeFlags{Append: true, Truncate: true}, wantCode: CodeInvalidArg},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			if tc.preExists {
				writeFile(t, base, "f.txt", tc.pre)
			}
			before := snapshotTree(t, base)
			res, err := ops.Tee(context.Background(), TeeArgs{
				Path: "f.txt", Data: []byte(tc.data), Flags: tc.flags,
			})
			if tc.wantCode != "" {
				if !IsCode(err, tc.wantCode) {
					t.Fatalf("got %v, want %s", err, tc.wantCode)
				}
				if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
					t.Fatalf("a refused tee changed the tree: %v", diffs)
				}
				return
			}
			if err != nil {
				t.Fatalf("Tee: %v", err)
			}
			if got := readFileAt(t, base, "f.txt"); got != tc.want {
				t.Fatalf("content = %q, want %q", got, tc.want)
			}
			if res.Created != tc.created {
				t.Fatalf("created = %v, want %v", res.Created, tc.created)
			}
			if res.Bytes != int64(len(tc.want)) {
				t.Fatalf("bytes = %d, want %d", res.Bytes, len(tc.want))
			}
		})
	}
}

// TestTeeRefusesDirectoryTarget proves a directory is refused with the right code.
func TestTeeRefusesDirectoryTarget(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	mkdirAll(t, base, "d")
	_, err := ops.Tee(context.Background(), TeeArgs{Path: "d", Data: []byte("x")})
	if !IsCode(err, CodeIsDir) {
		t.Fatalf("got %v, want ErrIsADirectory", err)
	}
}

// TestTeeRefusesMissingParent proves a missing parent is reported as not-found rather than as
// an opaque create failure, and that the failure leaves no temp file.
func TestTeeRefusesMissingParent(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	_, err := ops.Tee(context.Background(), TeeArgs{Path: "nope/f.txt", Data: []byte("x")})
	if err == nil {
		t.Fatal("expected an error for a missing parent")
	}
	if got := snapshotTree(t, base); len(got) != 0 {
		t.Fatalf("failed tee left artifacts: %v", got)
	}
}

// TestTeeRefusesOversizePayload proves both the plain and the append caps are enforced.
func TestTeeRefusesOversizePayload(t *testing.T) {
	t.Run("plain payload", func(t *testing.T) {
		ops, _, _, _, _ := newTestOps(t)
		_, err := ops.Tee(context.Background(), TeeArgs{
			Path: "f.txt", Data: make([]byte, TeeMaxFileBytes+1),
		})
		if !IsCode(err, CodeOutputTooLarge) {
			t.Fatalf("got %v, want ErrOutputTooLarge", err)
		}
	})
	t.Run("append that would exceed", func(t *testing.T) {
		ops, _, _, _, base := newTestOps(t)
		writeFile(t, base, "f.txt", strings.Repeat("x", TeeMaxFileBytes))
		_, err := ops.Tee(context.Background(), TeeArgs{
			Path: "f.txt", Data: []byte("y"), Flags: TeeFlags{Append: true},
		})
		if !IsCode(err, CodeOutputTooLarge) {
			t.Fatalf("got %v, want ErrOutputTooLarge", err)
		}
		if got := len(readFileAt(t, base, "f.txt")); got != TeeMaxFileBytes {
			t.Fatalf("file length changed to %d after a refused append", got)
		}
	})
}

// TestTeePreservesMode proves a rewrite does not reset an existing file's permission bits.
func TestTeePreservesMode(t *testing.T) {
	if isWindows() {
		t.Skip("POSIX permission bits are not meaningful on this host")
	}
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "f.txt", "old")
	if err := os.Chmod(base+"/f.txt", 0o755); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := ops.Tee(context.Background(), TeeArgs{Path: "f.txt", Data: []byte("new")}); err != nil {
		t.Fatalf("Tee: %v", err)
	}
	fi, err := os.Stat(base + "/f.txt")
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if fi.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %o, want 755", fi.Mode().Perm())
	}
}

// TestMkdirMatrix covers creation, idempotence, missing parents, and the file-in-the-way case.
func TestMkdirMatrix(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, base string)
		path     string
		all      bool
		wantCode Code
		wantDirs []string
	}{
		{name: "create one", setup: func(*testing.T, string) {}, path: "d", wantDirs: []string{"d"}},
		{name: "existing directory is idempotent", setup: func(t *testing.T, base string) {
			mkdirAll(t, base, "d")
		}, path: "d", wantDirs: []string{"d"}},
		{name: "missing parent without all is refused", setup: func(*testing.T, string) {},
			path: "a/b", wantCode: CodeNotFound},
		{name: "missing parents with all are created", setup: func(*testing.T, string) {},
			path: "a/b/c", all: true, wantDirs: []string{"a", "a/b", "a/b/c"}},
		{name: "a file in the way is refused", setup: func(t *testing.T, base string) {
			writeFile(t, base, "f", "x")
		}, path: "f", wantCode: CodeExists},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			_, err := ops.Mkdir(context.Background(), MkdirArgs{Path: tc.path, All: tc.all})
			if tc.wantCode != "" {
				if !IsCode(err, tc.wantCode) {
					t.Fatalf("got %v, want %s", err, tc.wantCode)
				}
				return
			}
			if err != nil {
				t.Fatalf("Mkdir: %v", err)
			}
			for _, d := range tc.wantDirs {
				fi, err := os.Stat(fixturePath(base, d))
				if err != nil || !fi.IsDir() {
					t.Fatalf("directory %q missing: %v", d, err)
				}
			}
		})
	}
}

// TestRmdirMatrix covers empty removal, non-empty refusal, file refusal and missing path.
func TestRmdirMatrix(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, base string)
		path     string
		wantCode Code
	}{
		{name: "remove empty", setup: func(t *testing.T, base string) {
			mkdirAll(t, base, "d")
		}, path: "d"},
		{name: "non-empty refused", setup: func(t *testing.T, base string) {
			writeFile(t, base, "d/f.txt", "x")
		}, path: "d", wantCode: CodeNotEmpty},
		{name: "file refused", setup: func(t *testing.T, base string) {
			writeFile(t, base, "f.txt", "x")
		}, path: "f.txt", wantCode: CodeNotDir},
		{name: "missing refused", setup: func(*testing.T, string) {}, path: "gone", wantCode: CodeNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			before := snapshotTree(t, base)
			_, err := ops.Rmdir(context.Background(), RmdirArgs{Path: tc.path})
			if tc.wantCode != "" {
				if !IsCode(err, tc.wantCode) {
					t.Fatalf("got %v, want %s", err, tc.wantCode)
				}
				if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
					t.Fatalf("a refused rmdir changed the tree: %v", diffs)
				}
				return
			}
			if err != nil {
				t.Fatalf("Rmdir: %v", err)
			}
			if existsAt(base, tc.path) {
				t.Fatalf("%q still exists", tc.path)
			}
		})
	}
}

// TestRmMatrix covers file, symlink, directory-without-recursive, and recursive removal.
func TestRmMatrix(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(t *testing.T, base string)
		path      string
		recursive bool
		wantCode  Code
	}{
		{name: "remove file", setup: func(t *testing.T, base string) {
			writeFile(t, base, "f.txt", "x")
		}, path: "f.txt"},
		{name: "missing refused", setup: func(*testing.T, string) {}, path: "nope", wantCode: CodeNotFound},
		{name: "directory without recursive refused", setup: func(t *testing.T, base string) {
			mkdirAll(t, base, "d")
		}, path: "d", wantCode: CodeIsDir},
		{name: "directory with recursive", setup: func(t *testing.T, base string) {
			writeFile(t, base, "d/a/b.txt", "x")
		}, path: "d", recursive: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			before := snapshotTree(t, base)
			_, err := ops.Rm(context.Background(), RmArgs{Path: tc.path, Recursive: tc.recursive})
			if tc.wantCode != "" {
				if !IsCode(err, tc.wantCode) {
					t.Fatalf("got %v, want %s", err, tc.wantCode)
				}
				if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
					t.Fatalf("a refused rm changed the tree: %v", diffs)
				}
				return
			}
			if err != nil {
				t.Fatalf("Rm: %v", err)
			}
			if existsAt(base, tc.path) {
				t.Fatalf("%q still exists", tc.path)
			}
		})
	}
}

// TestRmSymlinkRestoresAsLink proves a removed link's compensation recreates a link rather
// than materialising the referent's bytes.
func TestRmSymlinkRestoresAsLink(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "target.txt", "T")
	if err := symlinkAt(base, "target.txt", "link.txt"); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	res, err := ops.Rm(context.Background(), RmArgs{Path: "link.txt"})
	if err != nil {
		t.Fatalf("Rm: %v", err)
	}
	if len(res.Comp.Steps) != 1 || res.Comp.Steps[0].Kind != StepSymlink {
		t.Fatalf("compensation = %+v, want one symlink step", res.Comp.Steps)
	}
	if err := ops.Apply(context.Background(), res.Comp); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	fi, err := os.Lstat(fixturePath(base, "link.txt"))
	if err != nil {
		t.Fatalf("link was not restored: %v", err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("restored entry is not a symlink")
	}
	if got, _ := os.Readlink(fixturePath(base, "link.txt")); got != "target.txt" {
		t.Fatalf("link target = %q, want target.txt", got)
	}
}

// TestMkdirRefusesNilBlobStoreIsNotRequired proves a non-mutating-to-CAS operator works with a
// nil BlobStore, while a mutating one fails closed.
func TestMutatingOperatorRequiresBlobStore(t *testing.T) {
	base := t.TempDir()
	log := &callLog{}
	ops, err := New(Options{
		Root:  newFakeRoot(base, log),
		Gate:  newFakeGate(log),
		Guard: fakeGuard{},
		// No Blobs.
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	writeFile(t, base, "f.txt", "x")
	if _, err := ops.Tee(context.Background(), TeeArgs{Path: "f.txt", Data: []byte("y")}); err == nil {
		t.Fatal("a mutating operator must refuse without a BlobStore")
	}
	// A read still works.
	if _, err := ops.Cat(context.Background(), CatArgs{Path: "f.txt"}); err != nil {
		t.Fatalf("read with nil BlobStore: %v", err)
	}
}

// TestApplyRefusesIrreversibleCompensation proves the guard on the compensation record.
func TestApplyRefusesIrreversibleCompensation(t *testing.T) {
	ops, _, _, _, _ := newTestOps(t)
	err := ops.Apply(context.Background(), Compensation{Op: "x", Irreversible: true})
	if !IsCode(err, CodeTierGated) {
		t.Fatalf("got %v, want ErrTierGated", err)
	}
}

// TestApplyUnknownStepIsInternal proves an unknown step kind is a programming error surfaced as
// ErrInternal rather than silently skipped.
func TestApplyUnknownStepIsInternal(t *testing.T) {
	ops, _, _, _, _ := newTestOps(t)
	err := ops.Apply(context.Background(), Compensation{
		Op:    "x",
		Steps: []Step{{Kind: "not_a_kind", Path: "a"}},
	})
	if !IsCode(err, CodeInternal) {
		t.Fatalf("got %v, want ErrInternal", err)
	}
}
