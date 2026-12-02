package fsops

import (
	"context"
	"strings"
	"testing"
)

// TestSedProgramRoundTrip is the AST round-trip law: every accepted program's canonical
// spelling re-parses to the same AST. This is the property the fuzz target generalises, and
// having it as a table makes the specific productions readable.
func TestSedProgramRoundTrip(t *testing.T) {
	valid := []string{
		"s/a/b/",
		"s/a/b/g",
		"1,3s/a/b/",
		"1,3s/a/b/g",
		"1,1s/x/y/",
		"4,4s/a//",  // empty replacement is legal; empty find is not
		`s/a\/b/c/`, // escaped slash
		`s/\\/x/`,   // escaped backslash
		`s/\n/x/`,   // escaped newline
		`s/\t/x/`,
		`s/\r/x/`,
		"s/a b/c d/", // spaces are ordinary characters
		"s/!/?/",     // shell metacharacters are ordinary characters
		"2,10s/a/b/g",
		"999,1000s/a/b/",
		"s/ü/ö/",     // UTF-8 passes through
		"s/[a-z]/x/", // brackets are literal here, not a class
		"s/a*/x/",    // star is literal
		"s/^a$/x/",   // anchors are literal
	}
	for _, src := range valid {
		t.Run(src, func(t *testing.T) {
			prog, err := ParseSedProgram(src)
			if err != nil {
				t.Fatalf("ParseSedProgram(%q): %v", src, err)
			}
			if got := sedProgramString(prog); got != src {
				t.Fatalf("round-trip: %q -> %q", src, got)
			}
			// Parsing the canonical form again must be stable.
			again, err := ParseSedProgram(sedProgramString(prog))
			if err != nil {
				t.Fatalf("re-parse: %v", err)
			}
			if sedProgramString(again) != src {
				t.Fatalf("re-parse not stable: %q", sedProgramString(again))
			}
		})
	}
}

// TestSedProgramRejections pins each refusal, so a lenient parser change fails here rather
// than in a downstream "why did my file get mangled" report.
func TestSedProgramRejections(t *testing.T) {
	invalid := []struct {
		src  string
		why  string
		code Code
	}{
		{"", "empty", CodeInvalidProgram},
		{"s/a/b", "unterminated", CodeInvalidProgram},
		{"s/a/b/gg", "two flags", CodeInvalidProgram},
		{"s/a/b/i", "unknown flag", CodeInvalidProgram},
		{"s/a/b/p", "print flag is a scripting feature", CodeInvalidProgram},
		{"s/a/b/w f", "w flag writes a file", CodeInvalidProgram},
		{"s//b/", "empty find", CodeInvalidProgram},
		{"s/a/b/x", "unknown flag", CodeInvalidProgram},
		{"g/a/b/", "missing s", CodeInvalidProgram},
		{"s|a|b|", "wrong delimiter", CodeInvalidProgram},
		{"3d", "delete command", CodeInvalidProgram},
		{"3p", "print command", CodeInvalidProgram},
		{"1,$s/a/b/", "$ address", CodeInvalidProgram},
		{"/re/,/re/s/a/b/", "regex addresses", CodeInvalidProgram},
		{"0,1s/a/b/", "zero address", CodeInvalidProgram},
		{"2,1s/a/b/", "inverted range", CodeInvalidProgram},
		{"01,2s/a/b/", "leading zero", CodeInvalidProgram},
		{"s/a/\\d/", "unknown escape", CodeInvalidProgram},
		{"s/a/b\\", "trailing backslash", CodeInvalidProgram},
		{"s/a\tb/c/", "raw control byte", CodeInvalidProgram},
		{"1,2,3s/a/b/", "double range", CodeInvalidProgram},
		{"1,s/a/b/", "range without end", CodeInvalidProgram},
		{"s/a/b/ ", "trailing space", CodeInvalidProgram},
	}
	for _, tc := range invalid {
		t.Run(tc.why, func(t *testing.T) {
			prog, err := ParseSedProgram(tc.src)
			if err == nil {
				t.Fatalf("ParseSedProgram(%q) accepted; canonical form would be %q",
					tc.src, sedProgramString(prog))
			}
			if !IsCode(err, tc.code) {
				t.Fatalf("got %v, want %s", err, tc.code)
			}
		})
	}
}

// TestSedRejectedProgramHasNoEffect proves the refusal happens before any Gate call, so a
// rejected program cannot have touched the file. It compares the whole tree, so a partial
// write or a stray temp file fails too.
func TestSedRejectedProgramHasNoEffect(t *testing.T) {
	bad := []string{"s//x/", "s/a/b", "1,$s/a/b/", "s/a/\\q/"}
	for _, prog := range bad {
		t.Run(prog, func(t *testing.T) {
			ops, gate, _, _, base := newTestOps(t)
			writeFile(t, base, "f.txt", "a\nb\n")
			before := snapshotTree(t, base)
			_, err := ops.Sed(context.Background(), SedArgs{Path: "f.txt", Program: prog})
			if err == nil {
				t.Fatalf("program %q accepted", prog)
			}
			if gate.taintCommits() != 0 {
				t.Fatal("a rejected program authorised a read")
			}
			if len(ops.gateLog().snapshot()) != 0 {
				t.Fatalf("a rejected program made gate calls: %v", ops.gateLog().snapshot())
			}
			if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
				t.Fatalf("rejected program changed the tree: %v", diffs)
			}
		})
	}
}

// TestSedEffects is the effect table: exact input, exact program, exact output.
func TestSedEffects(t *testing.T) {
	cases := []struct {
		name    string
		content string
		program string
		want    string
		changed bool
	}{
		{"first only", "aaa\n", "s/a/X/", "Xaa\n", true},
		{"global", "aaa\n", "s/a/X/g", "XXX\n", true},
		{"all lines", "a\nb\na\n", "s/a/X/", "X\nb\nX\n", true},
		{"range line 2 no match", "a\nb\na\n", "2,2s/a/X/", "a\nb\na\n", false},
		{"range lines 2-3", "a\nb\na\n", "2,3s/a/X/", "a\nb\nX\n", true},
		{"no match unchanged", "abc\n", "s/z/X/", "abc\n", false},
		{"empty replacement", "abc\n", "s/b//", "ac\n", true},
		{"crlf preserved", "a\r\nb\r\n", "s/a/X/", "X\r\nb\r\n", true},
		{"crlf global", "a\r\na\r\n", "s/a/X/g", "X\r\nX\r\n", true},
		{"unterminated tail", "a\nb", "s/b/X/", "a\nX", true},
		{"empty file no-op", "", "s/a/X/", "", false},
		{"literal dot", "a.b\n", "s/./X/", "aXb\n", true},
		{"literal star", "a*b\n", "s/*/X/", "aXb\n", true},
		{"literal bracket", "a[b]c\n", "s/[b]/X/", "aXc\n", true},
		{"carriage return untouched", "a\r\n", "s/b/X/", "a\r\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			writeFile(t, base, "f.txt", tc.content)
			res, err := ops.Sed(context.Background(), SedArgs{Path: "f.txt", Program: tc.program})
			if err != nil {
				t.Fatalf("Sed: %v", err)
			}
			if got := readFileAt(t, base, "f.txt"); got != tc.want {
				t.Fatalf("content = %q, want %q", got, tc.want)
			}
			if res.Changed != tc.changed {
				t.Fatalf("changed = %v, want %v", res.Changed, tc.changed)
			}
		})
	}
}

// TestSedNoChangeWritesNothing proves an unchanged file is not rewritten: no CAS put and no
// temp file, so a no-op edit costs nothing and cannot perturb mtime.
func TestSedNoChangeWritesNothing(t *testing.T) {
	ops, _, _, blobs, base := newTestOps(t)
	writeFile(t, base, "f.txt", "abc\n")
	before := snapshotTree(t, base)
	res, err := ops.Sed(context.Background(), SedArgs{Path: "f.txt", Program: "s/zzz/y/"})
	if err != nil {
		t.Fatalf("Sed: %v", err)
	}
	if res.Changed {
		t.Fatal("reported a change for a non-matching program")
	}
	if len(blobs.puts()) != 0 {
		t.Fatalf("no-op write put blobs: %v", blobs.puts())
	}
	if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
		t.Fatalf("no-op write changed the tree: %v", diffs)
	}
}

// TestSedInverseEquality applies the operator then its compensation and requires the tree to
// be byte-identical.
func TestSedInverseEquality(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "f.txt", "alpha\nbeta\ngamma\n")
	before := snapshotTree(t, base)
	res, err := ops.Sed(context.Background(), SedArgs{Path: "f.txt", Program: "s/a/Z/g"})
	if err != nil {
		t.Fatalf("Sed: %v", err)
	}
	if got := readFileAt(t, base, "f.txt"); got == "alpha\nbeta\ngamma\n" {
		t.Fatal("the edit did not happen")
	}
	if err := ops.Apply(context.Background(), res.Comp); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
		t.Fatalf("compensation is not an exact inverse: %v", diffs)
	}
}

// TestSedRefusesOversizeFile proves the whole-file cap refuses rather than truncates, since a
// prefix edit written back would silently destroy the remainder.
func TestSedRefusesOversizeFile(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "big.txt", strings.Repeat("x", SedMaxFileBytes+1))
	before := snapshotTree(t, base)
	_, err := ops.Sed(context.Background(), SedArgs{Path: "big.txt", Program: "s/x/y/"})
	if !IsCode(err, CodeOutputTooLarge) {
		t.Fatalf("got %v, want ErrOutputTooLarge", err)
	}
	if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
		t.Fatalf("a refused edit changed the tree: %v", diffs)
	}
}
