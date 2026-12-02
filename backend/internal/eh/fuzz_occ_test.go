package eh

import (
	"fmt"
	"testing"
)

// ---------------------------------------------------------------------------
// Fuzz (c): OCC validator vs. brute-force SSI reference
//
// INVARIANT: for every ReadSet/WriteSet generation, the conflict verdict of the
// implementation equals the reference's, verdict for verdict and in the same
// order. Agreement is checked on the full verdict slice, so a disagreement in a
// reason, a pairing, or an ordering shows up — not merely a disagreement in
// "conflict or not".
//
// The generation is over a small path alphabet by design: the interesting
// cases are all near-misses on segment boundaries ("/r/a" vs "/r/ab"), and a
// wide random path space would dilute them.
// ---------------------------------------------------------------------------

// occPathAlphabet is the fixed witness universe. Every generated path is drawn
// from it (or built by segment concatenation), so ancestor/direct-child/
// prefix-sharing relationships are dense.
var occPathAlphabet = []string{
	"/r", "/r/a", "/r/ab", "/r/a/b", "/r/a/bc", "/r/a/c",
	"/r/b", "/r/x.go", "/r/y.txt", "/other", "/other/z",
	"/", "/r/a/b/c", "/r/.hidden",
}

// occGlobPatterns are the pattern shapes the matrix must handle.
var occGlobPatterns = []string{
	"*", "*.go", "**/*.go", "?.go", "a/*", "a/**", "**", "a/b", "*/*",
}

// occInput is a decoded fuzz case.
type occInput struct {
	universe []string
	reader   TxnSet
	writers  []TxnSet
}

// decodeOccInput turns raw bytes into a structured case: no panic on any input,
// every field bounded.
func decodeOccInput(raw []byte) occInput {
	const (
		maxReads   = 6
		maxWriters = 4
		maxWrites  = 3
		// layoutBytes is the per-item control stride.
		layoutBytes = 3
	)
	pos := 0
	next := func() (byte, bool) {
		if pos >= len(raw) {
			return 0, false
		}
		b := raw[pos]
		pos++
		return b, true
	}

	universe := append([]string(nil), occPathAlphabet...)
	reader := TxnSet{ID: "reader"}
	for i := 0; i < maxReads; i++ {
		ctl, ok := next()
		if !ok {
			break
		}
		kind := []string{PredContentRead, PredDirListing, PredGlobMatch}[int(ctl)%3]
		path := pickPath(universe, ctl>>2)
		p := Predicate{Kind: kind, Path: path}
		if kind == PredGlobMatch {
			pat, ok := next()
			if !ok {
				break
			}
			p.Pattern = occGlobPatterns[int(pat)%len(occGlobPatterns)]
		}
		reader = reader.AddReadConflictRange(p)
	}

	var writers []TxnSet
	for w := 0; w < maxWriters; w++ {
		ctx, ok := next()
		if !ok {
			break
		}
		set := TxnSet{ID: fmt.Sprintf("w%d", w)}
		for k := 0; k < maxWrites; k++ {
			ctl, ok := next()
			if !ok {
				break
			}
			if pos+layoutBytes > len(raw) {
				break
			}
			op := []string{OpCreate, OpModify, OpDelete, OpRename}[int(ctl)%4]
			wop := WriteOp{Op: op, Path: pickPath(universe, raw[pos])}
			pos++
			if op == OpRename {
				wop.FromPath = pickPath(universe, raw[pos])
				pos++
				// Stay inside the shapes a producer can legally emit
				// (fs_mv's rewrite guarantees a disjoint destination), so the
				// differential compares verdicts rather than boundary
				// validation.
				if ValidateWriteOp(wop) != nil {
					continue
				}
			}
			// A producer that removes or relocates a directory reports the
			// descendants it touched (fs_rm_r / fs_mv enumerate them). The
			// generator declares exactly the descendants its witness universe
			// implies, which is what a correct producer would do.
			if op == OpDelete || op == OpRename {
				wop.Subtree = declaredSubtree(wop, universe)
			}
			set = set.AddWriteConflictRange(wop)
		}
		writers = append(writers, set)
		_ = ctx
	}
	return occInput{universe: universe, reader: reader, writers: writers}
}

// declaredSubtree returns the descendants a correct producer would report for a
// directory delete or rename: everything in the witness universe strictly below
// whichever end is the directory.
func declaredSubtree(w WriteOp, universe []string) []string {
	roots := []string{w.Path}
	if w.FromPath != "" {
		roots = append(roots, w.FromPath)
	}
	var out []string
	for _, q := range universe {
		for _, root := range roots {
			if isStrictAncestor(root, q) {
				out = append(out, q)
				break
			}
		}
	}
	return out
}

// pickPath selects from the witness universe deterministically.
func pickPath(universe []string, sel byte) string {
	return universe[int(sel)%len(universe)]
}

// FuzzOCCValidatorDifferential is fuzz target (c).
func FuzzOCCValidatorDifferential(f *testing.F) {
	f.Add([]byte{0, 1, 2, 0, 3, 4, 5, 6})
	f.Add([]byte{3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{2, 1, 0, 1, 2, 3, 4, 5, 6, 7})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, raw []byte) {
		in := decodeOccInput(raw)

		got := ConflictsWith(in.reader, in.writers)
		want := referenceVerdicts(in.reader, in.writers, in.universe)

		gotV := verdictsOf(got)
		if len(gotV) != len(want) {
			t.Fatalf("verdict count: implementation %d, reference %d\n impl: %+v\n  ref: %+v",
				len(gotV), len(want), gotV, want)
		}
		for i := range want {
			if gotV[i] != want[i] {
				t.Fatalf("verdict[%d] disagrees\n impl: %+v\n  ref: %+v", i, gotV[i], want[i])
			}
		}

		// Validate must agree with ConflictsWith exactly: same verdicts, or no
		// error at all when the list is empty.
		err := Validate(in.reader, in.writers)
		if len(want) == 0 {
			if err != nil {
				t.Fatalf("Validate reported a conflict the reference did not: %v", err)
			}
			return
		}
		wc, ok := err.(*ErrWriteConflict)
		if !ok {
			t.Fatalf("err = %T (%v), want *ErrWriteConflict", err, err)
		}
		if n := len(wc.Conflicts); n != len(want) {
			t.Fatalf("Validate carried %d conflicts, want %d", n, len(want))
		}
		for _, c := range wc.Conflicts {
			if c.Reason == "" {
				t.Fatal("conflict carries no reason")
			}
		}

		// Determinism: an identical call must yield the identical verdicts.
		again := verdictsOf(ConflictsWith(in.reader, in.writers))
		if len(again) != len(gotV) {
			t.Fatal("conflict detection is not deterministic")
		}
		for i := range gotV {
			if again[i] != gotV[i] {
				t.Fatalf("verdict[%d] not stable across calls", i)
			}
		}
	})
}

// FuzzGlobMatchDifferential compares the iterative matcher against the
// recursive reference on inputs the conflict matrix cannot reach directly.
func FuzzGlobMatchDifferential(f *testing.F) {
	f.Add("*.go", "x.go")
	f.Add("a/**", "a/b/c")
	f.Add("a/*/c", "a/b/c")
	f.Add("?", "x")

	f.Fuzz(func(t *testing.T, pattern, path string) {
		// Bound both inputs: the contract is about small patterns and short
		// relative paths, and an unbounded pattern makes the exponential
		// reference useless rather than finding bugs.
		const (
			maxPatternBytes = 40
			maxPathBytes    = 60
		)
		if len(pattern) > maxPatternBytes || len(path) > maxPathBytes {
			return
		}
		if !globSafe(pattern) || !globSafe(path) {
			return
		}
		got := globMatch(pattern, path)
		want := refGlob(pattern, splitSegments(path))
		if got != want {
			t.Fatalf("globMatch(%q, %q) = %v, reference %v", pattern, path, got, want)
		}
	})
}

// globSafe restricts fuzz inputs to the character set the glob grammar allows:
// literals with no control bytes, no backslash escaping, and no empty segments.
func globSafe(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c < 0x20 || c == 0x7f:
			return false
		case c == '\\':
			return false
		}
	}
	// No empty segments: they are not expressible as canonical paths.
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '/' && s[i+1] == '/' {
			return false
		}
	}
	return s[0] != '/' && s[len(s)-1] != '/'
}
