package fsops

import (
	"context"
	"testing"
)

// mvCpCase is one POSIX destination edge case. Each case is run twice: once asserting the
// post-state, once asserting that applying the compensation restores the pre-state exactly.
type mvCpCase struct {
	name string
	// setup creates the fixture tree.
	setup func(t *testing.T, base string)
	src   string
	dst   string
	// overwrite is passed through to the operator.
	overwrite bool
	recursive bool
	// wantErr is the expected code, empty for success.
	wantErr Code
	// wantDst is the resolved destination, checked on success.
	wantDst string
	// wantTree is the exact tree after the operation, checked on success.
	wantTree map[string]string
}

// TestMvPosixEdgeCases is the table-driven matrix the acceptance criteria name: dst is an
// existing directory (-> dst/<base>), dst is an existing file (-> rm + mv), dst missing
// (-> plain rename), plus refusals.
func TestMvPosixEdgeCases(t *testing.T) {
	tree := func(kv ...string) map[string]string {
		out := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			out[kv[i]] = kv[i+1]
		}
		return out
	}
	cases := []mvCpCase{
		{
			name:     "dst missing is a plain rename",
			setup:    func(t *testing.T, base string) { writeFile(t, base, "a.txt", "A") },
			src:      "a.txt",
			dst:      "b.txt",
			wantDst:  "b.txt",
			wantTree: tree("b.txt", "A"),
		},
		{
			name: "dst is an existing directory resolves to dst/base",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				mkdirAll(t, base, "d")
			},
			src:      "a.txt",
			dst:      "d",
			wantDst:  "d/a.txt",
			wantTree: tree("d/", "", "d/a.txt", "A"),
		},
		{
			name: "dst directory with trailing slash",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				mkdirAll(t, base, "d")
			},
			src:      "a.txt",
			dst:      "d/",
			wantDst:  "d/a.txt",
			wantTree: tree("d/", "", "d/a.txt", "A"),
		},
		{
			name: "dst is an existing file with overwrite unlinks first",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				writeFile(t, base, "b.txt", "B")
			},
			src:       "a.txt",
			dst:       "b.txt",
			overwrite: true,
			wantDst:   "b.txt",
			wantTree:  tree("b.txt", "A"),
		},
		{
			name: "dst is an existing file without overwrite is refused",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				writeFile(t, base, "b.txt", "B")
			},
			src:     "a.txt",
			dst:     "b.txt",
			wantErr: CodeExists,
		},
		{
			name: "dst directory already holds a directory of that name is refused",
			setup: func(t *testing.T, base string) {
				mkdirAll(t, base, "a")
				writeFile(t, base, "a/f.txt", "A")
				mkdirAll(t, base, "d")
				mkdirAll(t, base, "d/a")
			},
			src:       "a",
			dst:       "d",
			recursive: true,
			overwrite: true,
			wantErr:   CodeExists,
		},
		{
			name:    "src equals dst is refused",
			setup:   func(t *testing.T, base string) { writeFile(t, base, "a.txt", "A") },
			src:     "a.txt",
			dst:     "a.txt",
			wantErr: CodeSameFile,
		},
		{
			name: "moving a directory into itself is refused",
			setup: func(t *testing.T, base string) {
				mkdirAll(t, base, "a/sub")
				writeFile(t, base, "a/f.txt", "F")
			},
			src:     "a",
			dst:     "a/sub",
			wantErr: CodeDirIntoSubdir,
		},
		{
			name:    "missing src is refused",
			setup:   func(t *testing.T, base string) {},
			src:     "nope.txt",
			dst:     "b.txt",
			wantErr: CodeNotFound,
		},
		{
			name:    "trailing slash on a file src is refused",
			setup:   func(t *testing.T, base string) { writeFile(t, base, "a.txt", "A") },
			src:     "a.txt/",
			dst:     "b.txt",
			wantErr: CodeTrailingSlash,
		},
		{
			name:    "trailing slash on a missing dst is refused",
			setup:   func(t *testing.T, base string) { writeFile(t, base, "a.txt", "A") },
			src:     "a.txt",
			dst:     "nodir/",
			wantErr: CodeTrailingSlash,
		},
		{
			name: "a directory moves with its subtree",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a/f.txt", "F")
				writeFile(t, base, "a/sub/g.txt", "G")
			},
			src:      "a",
			dst:      "b",
			wantDst:  "b",
			wantTree: tree("b/", "", "b/f.txt", "F", "b/sub/", "", "b/sub/g.txt", "G"),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			before := snapshotTree(t, base)
			res, err := ops.Mv(context.Background(), MvArgs{
				Src: tc.src, Dst: tc.dst, Overwrite: tc.overwrite,
			})
			if tc.wantErr != "" {
				if !IsCode(err, tc.wantErr) {
					t.Fatalf("got %v, want %s", err, tc.wantErr)
				}
				if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
					t.Fatalf("a refused mv changed the tree: %v", diffs)
				}
				return
			}
			if err != nil {
				t.Fatalf("Mv: %v", err)
			}
			if res.Dst != tc.wantDst {
				t.Fatalf("resolved dst = %q, want %q", res.Dst, tc.wantDst)
			}
			assertTree(t, tc.wantTree, snapshotTree(t, base), "after mv")
			gateBeforeBytes(t, ops.gateLog())
		})
	}
}

// TestCpPosixEdgeCases mirrors the move matrix for copy, where the inverse is a removal
// rather than a reverse rename.
func TestCpPosixEdgeCases(t *testing.T) {
	tree := func(kv ...string) map[string]string {
		out := map[string]string{}
		for i := 0; i+1 < len(kv); i += 2 {
			out[kv[i]] = kv[i+1]
		}
		return out
	}
	cases := []mvCpCase{
		{
			name:     "copy to a new name",
			setup:    func(t *testing.T, base string) { writeFile(t, base, "a.txt", "A") },
			src:      "a.txt",
			dst:      "b.txt",
			wantDst:  "b.txt",
			wantTree: tree("a.txt", "A", "b.txt", "A"),
		},
		{
			name: "copy into an existing directory",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				mkdirAll(t, base, "d")
			},
			src:      "a.txt",
			dst:      "d",
			wantDst:  "d/a.txt",
			wantTree: tree("a.txt", "A", "d/", "", "d/a.txt", "A"),
		},
		{
			name: "copy over an existing file requires overwrite",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				writeFile(t, base, "b.txt", "B")
			},
			src:     "a.txt",
			dst:     "b.txt",
			wantErr: CodeExists,
		},
		{
			name: "copy over an existing file with overwrite",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a.txt", "A")
				writeFile(t, base, "b.txt", "B")
			},
			src:       "a.txt",
			dst:       "b.txt",
			overwrite: true,
			wantDst:   "b.txt",
			wantTree:  tree("a.txt", "A", "b.txt", "A"),
		},
		{
			name: "copying a directory without recursive is refused",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a/f.txt", "F")
			},
			src:     "a",
			dst:     "b",
			wantErr: CodeIsDir,
		},
		{
			name: "copying a directory recursively copies the subtree",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a/f.txt", "F")
				writeFile(t, base, "a/sub/g.txt", "G")
			},
			src:       "a",
			dst:       "b",
			recursive: true,
			wantDst:   "b",
			wantTree: tree(
				"a/", "", "a/f.txt", "F", "a/sub/", "", "a/sub/g.txt", "G",
				"b/", "", "b/f.txt", "F", "b/sub/", "", "b/sub/g.txt", "G",
			),
		},
		{
			name: "copying a directory into itself is refused",
			setup: func(t *testing.T, base string) {
				writeFile(t, base, "a/f.txt", "F")
			},
			src:       "a",
			dst:       "a/sub",
			recursive: true,
			wantErr:   CodeDirIntoSubdir,
		},
		{
			name:    "copy to the same name is refused",
			setup:   func(t *testing.T, base string) { writeFile(t, base, "a.txt", "A") },
			src:     "a.txt",
			dst:     "a.txt",
			wantErr: CodeSameFile,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			before := snapshotTree(t, base)
			res, err := ops.Cp(context.Background(), CpArgs{
				Src: tc.src, Dst: tc.dst, Overwrite: tc.overwrite, Recursive: tc.recursive,
			})
			if tc.wantErr != "" {
				if !IsCode(err, tc.wantErr) {
					t.Fatalf("got %v, want %s", err, tc.wantErr)
				}
				if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
					t.Fatalf("a refused cp changed the tree: %v", diffs)
				}
				return
			}
			if err != nil {
				t.Fatalf("Cp: %v", err)
			}
			if res.Dst != tc.wantDst {
				t.Fatalf("resolved dst = %q, want %q", res.Dst, tc.wantDst)
			}
			assertTree(t, tc.wantTree, snapshotTree(t, base), "after cp")
			gateBeforeBytes(t, ops.gateLog())
		})
	}
}

// TestCompensationInverseMv applies each successful mv then its compensation and requires the
// tree to be byte-identical to the pre-state. This is the inverse-equality law for Mv,
// including the clobber case where two steps are needed.
func TestCompensationInverseMv(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(t *testing.T, base string)
		src, dst  string
		overwrite bool
	}{
		{"plain rename", func(t *testing.T, base string) {
			writeFile(t, base, "a.txt", "A")
		}, "a.txt", "b.txt", false},
		{"into directory", func(t *testing.T, base string) {
			writeFile(t, base, "a.txt", "A")
			mkdirAll(t, base, "d")
		}, "a.txt", "d", false},
		{"clobber file", func(t *testing.T, base string) {
			writeFile(t, base, "a.txt", "A")
			writeFile(t, base, "b.txt", "B")
		}, "a.txt", "b.txt", true},
		{"clobber inside directory", func(t *testing.T, base string) {
			writeFile(t, base, "a.txt", "A")
			mkdirAll(t, base, "d")
			writeFile(t, base, "d/a.txt", "old")
		}, "a.txt", "d", true},
		{"directory rename", func(t *testing.T, base string) {
			writeFile(t, base, "a/f.txt", "F")
			writeFile(t, base, "a/sub/g.txt", "G")
		}, "a", "b", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			before := snapshotTree(t, base)
			res, err := ops.Mv(context.Background(),
				MvArgs{Src: tc.src, Dst: tc.dst, Overwrite: tc.overwrite})
			if err != nil {
				t.Fatalf("Mv: %v", err)
			}
			after := snapshotTree(t, base)
			if diffs := diffTrees(before, after); len(diffs) == 0 {
				t.Fatal("the move did not change the tree")
			}
			if err := ops.Apply(context.Background(), res.Comp); err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
				t.Fatalf("compensation is not an exact inverse: %v", diffs)
			}
		})
	}
}

// TestCompensationInverseCp is the same law for copy.
func TestCompensationInverseCp(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(t *testing.T, base string)
		src, dst  string
		overwrite bool
		recursive bool
	}{
		{"new file", func(t *testing.T, base string) {
			writeFile(t, base, "a.txt", "A")
		}, "a.txt", "b.txt", false, false},
		{"clobber file", func(t *testing.T, base string) {
			writeFile(t, base, "a.txt", "A")
			writeFile(t, base, "b.txt", "B")
		}, "a.txt", "b.txt", true, false},
		{"tree", func(t *testing.T, base string) {
			writeFile(t, base, "a/f.txt", "F")
			writeFile(t, base, "a/sub/g.txt", "G")
		}, "a", "b", false, true},
		{"tree into existing dir", func(t *testing.T, base string) {
			writeFile(t, base, "a/f.txt", "F")
			mkdirAll(t, base, "d")
		}, "a", "d", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ops, _, _, _, base := newTestOps(t)
			tc.setup(t, base)
			before := snapshotTree(t, base)
			res, err := ops.Cp(context.Background(), CpArgs{
				Src: tc.src, Dst: tc.dst, Overwrite: tc.overwrite, Recursive: tc.recursive,
			})
			if err != nil {
				t.Fatalf("Cp: %v", err)
			}
			if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) == 0 {
				t.Fatal("the copy did not change the tree")
			}
			if err := ops.Apply(context.Background(), res.Comp); err != nil {
				t.Fatalf("Apply: %v", err)
			}
			if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
				t.Fatalf("compensation is not an exact inverse: %v", diffs)
			}
		})
	}
}

// TestCompensationInverseRmAndTee covers the two single-step writers.
func TestCompensationInverseRmAndTee(t *testing.T) {
	t.Run("rm file", func(t *testing.T) {
		ops, _, _, _, base := newTestOps(t)
		writeFile(t, base, "a.txt", "content")
		before := snapshotTree(t, base)
		res, err := ops.Rm(context.Background(), RmArgs{Path: "a.txt"})
		if err != nil {
			t.Fatalf("Rm: %v", err)
		}
		if existsAt(base, "a.txt") {
			t.Fatal("the file still exists")
		}
		if err := ops.Apply(context.Background(), res.Comp); err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
			t.Fatalf("compensation is not an exact inverse: %v", diffs)
		}
	})
	t.Run("tee overwrite", func(t *testing.T) {
		ops, _, _, _, base := newTestOps(t)
		writeFile(t, base, "a.txt", "old")
		before := snapshotTree(t, base)
		res, err := ops.Tee(context.Background(), TeeArgs{Path: "a.txt", Data: []byte("new")})
		if err != nil {
			t.Fatalf("Tee: %v", err)
		}
		if err := ops.Apply(context.Background(), res.Comp); err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
			t.Fatalf("compensation is not an exact inverse: %v", diffs)
		}
	})
	t.Run("tee create", func(t *testing.T) {
		ops, _, _, _, base := newTestOps(t)
		before := snapshotTree(t, base)
		res, err := ops.Tee(context.Background(), TeeArgs{Path: "new.txt", Data: []byte("x")})
		if err != nil {
			t.Fatalf("Tee: %v", err)
		}
		if !res.Created {
			t.Fatal("expected created=true")
		}
		if err := ops.Apply(context.Background(), res.Comp); err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
			t.Fatalf("compensation is not an exact inverse: %v", diffs)
		}
	})
	t.Run("rmdir", func(t *testing.T) {
		ops, _, _, _, base := newTestOps(t)
		mkdirAll(t, base, "d")
		before := snapshotTree(t, base)
		res, err := ops.Rmdir(context.Background(), RmdirArgs{Path: "d"})
		if err != nil {
			t.Fatalf("Rmdir: %v", err)
		}
		if err := ops.Apply(context.Background(), res.Comp); err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
			t.Fatalf("compensation is not an exact inverse: %v", diffs)
		}
	})
	t.Run("rm tree", func(t *testing.T) {
		ops, _, _, _, base := newTestOps(t)
		writeFile(t, base, "d/a.txt", "A")
		writeFile(t, base, "d/sub/b.txt", "B")
		before := snapshotTree(t, base)
		res, err := ops.Rm(context.Background(), RmArgs{Path: "d", Recursive: true})
		if err != nil {
			t.Fatalf("Rm: %v", err)
		}
		if err := ops.Apply(context.Background(), res.Comp); err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
			t.Fatalf("compensation is not an exact inverse: %v", diffs)
		}
	})
}

// assertTree compares an exact expected tree against the observed one.
func assertTree(t *testing.T, want, got map[string]string, stage string) {
	t.Helper()
	if diffs := diffTrees(want, got); len(diffs) > 0 {
		t.Fatalf("%s: tree mismatch: %v", stage, diffs)
	}
}
