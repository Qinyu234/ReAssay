package eh

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Differential reference: the conflict matrix, computed a different way
//
// The implementation in occ.go decides conflicts with string prefix tests on
// the two operands. The reference below instead enumerates the *affected path
// set* of a write from an explicit witness universe and compares segment
// slices. Different data structure, different failure modes, same contract —
// which is what makes a disagreement informative rather than a restatement.
//
// It implements the rule as written in concurrency.md §3, not an idealized
// semantics:
//   - ContentRead(p) conflicts with a write to p, a rename of p, and any
//     directory move/delete where p is inside the moved/deleted subtree.
//   - DirListing(d) conflicts with a direct child create/delete/rename and with
//     an ancestor move/delete, never with a content edit.
//   - GlobMatch(d,pat) conflicts with a matching path's create/delete/rename
//     and with an ancestor move/delete.
// ---------------------------------------------------------------------------

// referenceConflicts reports whether predicate p is invalidated by write w,
// given a witness universe of existing paths.
func referenceConflicts(p Predicate, w WriteOp, universe []string) bool {
	movedDirs := movedOrDeletedDirs(w)

	// Ancestor rule: applies to every predicate kind.
	for _, dir := range movedDirs {
		if refStrictAncestor(dir, p.Path) {
			return true
		}
	}

	names := changedNames(w, universe)
	switch p.Kind {
	case PredContentRead:
		// A content read observes bytes at exactly one path, so the conflict
		// condition is membership in the set of paths whose bytes or existence
		// the write changed. Derived as a set here rather than as pairwise
		// comparisons, so a disagreement with the implementation is visible.
		for _, changed := range contentChanged(w) {
			if changed == p.Path {
				return true
			}
		}
		return false
	case PredDirListing:
		// A listing observes the SET OF NAMES in one directory. Deleting or
		// moving the directory itself destroys the observation, and a
		// content-only edit changes no name at all.
		if observedRootChanged(p.Path, w) {
			return true
		}
		for _, n := range names {
			if refDirectChild(p.Path, n) {
				return true
			}
		}
		return false
	case PredGlobMatch:
		// A glob expansion observes the set of matching names under its base,
		// so it is sensitive to the base disappearing as well as to any
		// matching name changing.
		if observedRootChanged(p.Path, w) {
			return true
		}
		for _, n := range names {
			if refMatchUnder(p.Path, p.Pattern, n) {
				return true
			}
		}
		return false
	}
	panic("referenceConflicts: unknown kind " + p.Kind)
}

// contentChanged enumerates the paths whose BYTES or existence the write
// changes, which is exactly what a ContentRead observes. A modify changes the
// target's bytes; a create makes a previously absent path present; a delete
// removes it; a rename does both at its source and destination.
func contentChanged(w WriteOp) []string {
	switch w.Op {
	case OpModify, OpCreate:
		return []string{w.Path}
	case OpDelete:
		return []string{w.Path}
	case OpRename:
		if w.FromPath == "" {
			return []string{w.Path}
		}
		return []string{w.Path, w.FromPath}
	}
	panic("contentChanged: unknown op " + w.Op)
}

// changedNames enumerates every path whose DIRECTORY ENTRY changes: the write
// target's name, the rename source's name, and every descendant of a subtree
// that moved or vanished.
//
// Content edits contribute nothing here: they change bytes, not names. That is
// the property the DirListing and GlobMatch rows of the matrix turn on, and
// decomposing it as "changed names" rather than "affected paths" is what makes
// this reference fail differently from the implementation if either is wrong.
//
// Descendants come from two independent sources on purpose: the write's declared
// Subtree (what the producer actually touched) and the witness universe (what
// the reference can see must exist). A write that declares nothing while the
// universe shows a descendant still has to conflict, which is how the reference
// catches a producer that under-reports.
func changedNames(w WriteOp, universe []string) []string {
	if w.Op == OpModify {
		return nil
	}
	out := []string{w.Path}
	roots := []string{w.Path}
	if w.FromPath != "" {
		out = append(out, w.FromPath)
		roots = append(roots, w.FromPath)
	}
	out = append(out, w.Subtree...)
	if w.Op == OpDelete || w.Op == OpRename {
		for _, q := range universe {
			for _, root := range roots {
				if refStrictAncestor(root, q) {
					out = append(out, q)
				}
			}
		}
	}
	return out
}

// movedOrDeletedDirs returns the paths that acted as a directory being moved or
// deleted. Only a rename or delete can invalidate an entire subtree, and only
// the source of a rename (the destination gains content, which no predicate
// except a direct-child or glob can observe).
func movedOrDeletedDirs(w WriteOp) []string {
	switch w.Op {
	case OpDelete:
		return []string{w.Path}
	case OpRename:
		if w.FromPath == "" {
			return nil
		}
		return []string{w.FromPath}
	}
	return nil
}

// refStrictAncestor compares segment slices rather than string prefixes, so a
// "/r/a" vs "/r/ab" boundary bug shows up as a disagreement.
//
// The root is represented as zero segments, which makes it an ancestor of every
// non-root path for free: the loop over zero segments passes and only the
// length comparison can decide.
func refStrictAncestor(dir, child string) bool {
	d, c := splitSegments(dir), splitSegments(child)
	if len(d) >= len(c) {
		return false
	}
	for i := range d {
		if d[i] != c[i] {
			return false
		}
	}
	return true
}

// refDirectChild reports whether child is exactly one segment below parent.
func refDirectChild(parent, child string) bool {
	p, c := splitSegments(parent), splitSegments(child)
	if len(c) != len(p)+1 {
		return false
	}
	for i := range p {
		if p[i] != c[i] {
			return false
		}
	}
	return true
}

// refMatchUnder reports whether path is base or below base and matches the
// pattern, evaluated segment-wise.
func refMatchUnder(base, pattern, path string) bool {
	if pattern == "" {
		return path == base
	}
	bs, ps := splitSegments(base), splitSegments(path)
	if len(ps) < len(bs) {
		return false
	}
	for i := range bs {
		if bs[i] != ps[i] {
			return false
		}
	}
	rel := ps[len(bs):]
	if len(rel) == 0 {
		rel = []string{"."}
	}
	return refGlob(pattern, rel)
}

// refGlob matches a pattern against a segment slice, recursively.
func refGlob(pattern string, segs []string) bool {
	return refGlobSegs(strings.Split(pattern, "/"), segs)
}

func refGlobSegs(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if refGlobSegs(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	if !refGlobSeg(pat[0], segs[0]) {
		return false
	}
	return refGlobSegs(pat[1:], segs[1:])
}

// refGlobSeg matches one segment by recursive descent, deliberately unlike the
// implementation's iterative backtracking.
func refGlobSeg(pat, seg string) bool {
	if pat == "" {
		return seg == ""
	}
	switch pat[0] {
	case '*':
		for i := 0; i <= len(seg); i++ {
			if refGlobSeg(pat[1:], seg[i:]) {
				return true
			}
		}
		return false
	case '?':
		return seg != "" && refGlobSeg(pat[1:], seg[1:])
	}
	if seg == "" || seg[0] != pat[0] {
		return false
	}
	return refGlobSeg(pat[1:], seg[1:])
}

// splitSegments splits a canonical path into non-empty segments.
func splitSegments(p string) []string {
	if p == "" {
		return nil
	}
	parts := strings.Split(p, "/")
	out := parts[:0]
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// conflictVerdict is a test-local projection of a Conflict, for verbatim
// comparison against the reference.
type conflictVerdict struct {
	ReaderID  string
	WriterID  string
	PredKind  string
	PredPath  string
	PredPat   string
	WriteOp   string
	WritePath string
	FromPath  string
}

func verdictsOf(cs []Conflict) []conflictVerdict {
	out := make([]conflictVerdict, len(cs))
	for i, c := range cs {
		out[i] = conflictVerdict{
			ReaderID:  c.ReaderID,
			WriterID:  c.WriterID,
			PredKind:  c.Predicate.Kind,
			PredPath:  c.Predicate.Path,
			PredPat:   c.Predicate.Pattern,
			WriteOp:   c.Write.Op,
			WritePath: c.Write.Path,
			FromPath:  c.Write.FromPath,
		}
	}
	return out
}

// referenceVerdicts computes the expected conflict list in the same
// read-major/write-order sequence, so ordering is compared too.
func referenceVerdicts(reader TxnSet, writers []TxnSet, universe []string) []conflictVerdict {
	var out []conflictVerdict
	for _, rp := range reader.Reads {
		for _, w := range writers {
			for _, op := range w.Writes {
				if !referenceConflicts(rp, op, universe) {
					continue
				}
				out = append(out, conflictVerdict{
					ReaderID:  reader.ID,
					WriterID:  w.ID,
					PredKind:  rp.Kind,
					PredPath:  rp.Path,
					PredPat:   rp.Pattern,
					WriteOp:   op.Op,
					WritePath: op.Path,
					FromPath:  op.FromPath,
				})
			}
		}
	}
	return out
}

// TestConflictMatrixTrickyVectors pins the segment-boundary rules explicitly.
func TestConflictMatrixTrickyVectors(t *testing.T) {
	tests := []struct {
		name   string
		read   Predicate
		write  WriteOp
		want   bool
		reason string
	}{
		{
			name:  "ContentRead of a sibling is untouched by a content edit",
			read:  Predicate{Kind: PredContentRead, Path: "/r/a"},
			write: WriteOp{Path: "/r/b", Op: OpModify},
			want:  false,
		},
		{
			name:  "ContentRead of the same path conflicts",
			read:  Predicate{Kind: PredContentRead, Path: "/r/a"},
			write: WriteOp{Path: "/r/a", Op: OpModify},
			want:  true,
		},
		{
			name:  "prefix-shared sibling /r/ab is NOT inside /r/a",
			read:  Predicate{Kind: PredContentRead, Path: "/r/ab/c"},
			write: WriteOp{Path: "/r/a", Op: OpDelete},
			want:  false,
		},
		{
			name:  "ancestor delete conflicts",
			read:  Predicate{Kind: PredContentRead, Path: "/r/a/b"},
			write: WriteOp{Path: "/r/a", Op: OpDelete},
			want:  true,
		},
		{
			name:  "ancestor rename conflicts",
			read:  Predicate{Kind: PredContentRead, Path: "/r/a/b"},
			write: WriteOp{Path: "/r/z", Op: OpRename, FromPath: "/r/a"},
			want:  true,
		},
		{
			name:  "negative absence read conflicts with a create",
			read:  Predicate{Kind: PredContentRead, Path: "/r/missing"},
			write: WriteOp{Path: "/r/missing", Op: OpCreate},
			want:  true,
		},
		{
			name:  "DirListing ignores a sibling content edit",
			read:  Predicate{Kind: PredDirListing, Path: "/r"},
			write: WriteOp{Path: "/r/a", Op: OpModify},
			want:  false,
		},
		{
			name:  "DirListing sees a direct child create",
			read:  Predicate{Kind: PredDirListing, Path: "/r"},
			write: WriteOp{Path: "/r/new", Op: OpCreate},
			want:  true,
		},
		{
			name:  "DirListing does NOT see a grandchild create",
			read:  Predicate{Kind: PredDirListing, Path: "/r"},
			write: WriteOp{Path: "/r/a/deep", Op: OpCreate},
			want:  false,
		},
		{
			name:  "DirListing sees a direct child rename away",
			read:  Predicate{Kind: PredDirListing, Path: "/r"},
			write: WriteOp{Path: "/elsewhere/a", Op: OpRename, FromPath: "/r/a"},
			want:  true,
		},
		{
			name:  "DirListing sees an ancestor delete",
			read:  Predicate{Kind: PredDirListing, Path: "/r/a"},
			write: WriteOp{Path: "/r", Op: OpDelete},
			want:  true,
		},
		{
			name:  "GlobMatch sees a matching create",
			read:  Predicate{Kind: PredGlobMatch, Path: "/r", Pattern: "*.go"},
			write: WriteOp{Path: "/r/x.go", Op: OpCreate},
			want:  true,
		},
		{
			name:  "GlobMatch ignores a non-matching sibling",
			read:  Predicate{Kind: PredGlobMatch, Path: "/r", Pattern: "*.go"},
			write: WriteOp{Path: "/r/x.txt", Op: OpCreate},
			want:  false,
		},
		{
			name:  "GlobMatch with ** crosses segments",
			read:  Predicate{Kind: PredGlobMatch, Path: "/r", Pattern: "**/*.go"},
			write: WriteOp{Path: "/r/a/b/c.go", Op: OpCreate},
			want:  true,
		},
		{
			name:  "GlobMatch ignores a content edit inside a matching file",
			read:  Predicate{Kind: PredGlobMatch, Path: "/r", Pattern: "*.go"},
			write: WriteOp{Path: "/r/x.go", Op: OpModify},
			want:  false,
		},
	}

	universe := []string{"/r", "/r/a", "/r/a/b", "/r/a/deep", "/r/ab", "/r/ab/c", "/r/b", "/r/x.go"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader := TxnSet{ID: "reader"}.AddReadConflictRange(tc.read)
			writer := TxnSet{ID: "writer"}.AddWriteConflictRange(tc.write)
			got := ConflictsWith(reader, []TxnSet{writer})
			if (len(got) > 0) != tc.want {
				t.Fatalf("conflict = %v (%d found), want %v", len(got) > 0, len(got), tc.want)
			}
			if ref := referenceConflicts(tc.read, tc.write, universe); ref != tc.want {
				t.Fatalf("reference disagrees with the pinned expectation: reference=%v want=%v", ref, tc.want)
			}
			if tc.want && got[0].Reason == "" {
				t.Fatal("conflict carries no reason")
			}
		})
	}
}

// TestGlobMatchCases pins the matcher itself.
func TestGlobMatchCases(t *testing.T) {
	tests := []struct {
		pattern, path string
		want          bool
	}{
		{"*.go", "x.go", true},
		{"*.go", "a/x.go", false},
		{"**/*.go", "a/x.go", true},
		{"**/*.go", "x.go", true},
		{"a/**", "a/b/c", true},
		{"a/**", "b/c", false},
		{"?.go", "x.go", true},
		{"?.go", "xy.go", false},
		{"*", "x", true},
		{"*", "a/b", false},
		{"a/b", "a/b", true},
		{"a/*/c", "a/b/c", true},
		{"a/*/c", "a/b/d", false},
	}
	for _, tc := range tests {
		if got := globMatch(tc.pattern, tc.path); got != tc.want {
			t.Errorf("globMatch(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
		if got := refGlob(tc.pattern, splitSegments(tc.path)); got != tc.want {
			t.Errorf("reference glob(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}

// TestAddConflictRangeHasValueSemantics pins immutability at the boundary.
func TestAddConflictRangeHasValueSemantics(t *testing.T) {
	base := TxnSet{ID: "t"}
	withRead := base.AddReadConflictRange(Predicate{Kind: PredContentRead, Path: "/r/a"})
	withWrite := base.AddWriteConflictRange(WriteOp{Path: "/r/a", Op: OpModify})

	if len(base.Reads) != 0 || len(base.Writes) != 0 {
		t.Fatalf("base was mutated: %+v", base)
	}
	if len(withRead.Reads) != 1 || len(withRead.Writes) != 0 {
		t.Fatalf("read variant = %+v", withRead)
	}
	if len(withWrite.Writes) != 1 || len(withWrite.Reads) != 0 {
		t.Fatalf("write variant = %+v", withWrite)
	}
	// Deriving twice from the same value must not alias the backing array.
	a := withRead.AddReadConflictRange(Predicate{Kind: PredDirListing, Path: "/r"})
	b := withRead.AddReadConflictRange(Predicate{Kind: PredGlobMatch, Path: "/r", Pattern: "*"})
	if a.Reads[1].Kind == b.Reads[1].Kind {
		t.Fatalf("derived sets share a backing array: %v / %v", a.Reads, b.Reads)
	}
}

// TestValidateReportsEveryConflictInOrder asserts the exact conflict slice,
// not merely that an error occurred.
func TestValidateReportsEveryConflictInOrder(t *testing.T) {
	reader := TxnSet{ID: "reader"}.
		AddReadConflictRange(Predicate{Kind: PredContentRead, Path: "/r/a"}).
		AddReadConflictRange(Predicate{Kind: PredDirListing, Path: "/r"})

	writers := []TxnSet{
		(TxnSet{ID: "w1"}).AddWriteConflictRange(WriteOp{Path: "/r/a", Op: OpModify}),
		(TxnSet{ID: "w2"}).AddWriteConflictRange(WriteOp{Path: "/r/new", Op: OpCreate}),
		(TxnSet{ID: "w3"}).AddWriteConflictRange(WriteOp{Path: "/other", Op: OpModify}),
	}

	err := Validate(reader, writers)
	if err == nil {
		t.Fatal("want a conflict error")
	}
	wc, ok := err.(*ErrWriteConflict)
	if !ok {
		t.Fatalf("err = %T, want *ErrWriteConflict", err)
	}
	want := []conflictVerdict{
		{ReaderID: "reader", WriterID: "w1", PredKind: PredContentRead, PredPath: "/r/a", WriteOp: OpModify, WritePath: "/r/a"},
		{ReaderID: "reader", WriterID: "w2", PredKind: PredDirListing, PredPath: "/r", WriteOp: OpCreate, WritePath: "/r/new"},
	}
	got := verdictsOf(wc.Conflicts)
	if len(got) != len(want) {
		t.Fatalf("got %d conflicts, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("conflict[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}

	// A disjoint set must validate cleanly.
	clean := (TxnSet{ID: "clean"}).AddWriteConflictRange(WriteOp{Path: "/elsewhere/x", Op: OpCreate})
	if err := Validate(reader, []TxnSet{clean}); err != nil {
		t.Fatalf("disjoint writes reported a conflict: %v", err)
	}
}
