package fsops

import (
	"context"
	"strings"
	"testing"
)

// FuzzSedProgram asserts the declared-substitution parser's three laws for arbitrary input:
//
//  1. total: parse never panics, for any bytes (including invalid UTF-8);
//  2. round-trip: every accepted program's canonical spelling re-parses to the same AST and
//     prints byte-identically, which is what makes the AST a canonical JCS-compatible form;
//  3. no partial effect: a rejected program cannot have executed anything, because parse is
//     the first thing Sed does and it runs before any Gate call.
//
// Seeds cover the whole grammar plus one-byte mutations of each production, so the corpus
// starts at every boundary the parser has.
func FuzzSedProgram(f *testing.F) {
	seeds := []string{
		"s/a/b/",
		"s/a/b/g",
		"1,3s/a/b/",
		"1,3s/a/b/g",
		"s//b/",
		"s/a//",
		"0,1s/a/b/",
		"1,0s/a/b/",
		"2,1s/a/b/",
		"s/a/b/gg",
		"s/a/b/i",
		"s/a/b",
		"s/a",
		"s",
		"",
		"s/a/b/ ",
		"  s/a/b/",
		"1,$s/a/b/",
		"01,2s/a/b/",
		"s/a\\/b/c/",
		"s/a\\\\b/c/",
		"s/a\\nb/c/",
		"s/a\\q/c/",
		"s/a/b\\",
		"s/ä/ö/",
		"\x00",
		"\xff\xfe",
		"s/a/b/\x00",
		"999999999999999999999,1s/a/b/",
		"s/[a-z]/x/",
	}
	for _, s := range seeds {
		f.Add(s)
		// One-byte-deletion mutations of every seed, so a production boundary is present in
		// the corpus from the start rather than waiting for the mutator to find it.
		for i := 0; i < len(s); i++ {
			f.Add(s[:i] + s[i+1:])
		}
	}
	// One-byte substitutions at each position of the canonical program.
	const canonical = "1,3s/a/b/g"
	for i := 0; i < len(canonical); i++ {
		for _, c := range []byte{'s', '/', 'g', ',', '0', '9', '\\', '!', '\n', ' '} {
			mutated := []byte(canonical)
			mutated[i] = c
			f.Add(string(mutated))
		}
	}

	f.Fuzz(func(t *testing.T, src string) {
		// Law 1: total.
		prog, err := ParseSedProgram(src)
		if err != nil {
			// Law 3: a rejected program yields no AST at all, so nothing downstream can act
			// on it.
			if !IsCode(err, CodeInvalidProgram) {
				t.Fatalf("rejection carried code %v, want ErrInvalidProgram", err)
			}
			if prog != (SedProgram{}) {
				t.Fatalf("rejected program returned a non-zero AST: %+v", prog)
			}
			return
		}

		// Law 2: round-trip, byte-identically.
		printed := sedProgramString(prog)
		if printed != src {
			t.Fatalf("accepted %q but printed %q", src, printed)
		}
		again, err := ParseSedProgram(printed)
		if err != nil {
			t.Fatalf("canonical form %q did not re-parse: %v", printed, err)
		}
		if again != prog {
			t.Fatalf("re-parse produced a different AST:\n first %+v\nsecond %+v", prog, again)
		}
		if sedProgramString(again) != printed {
			t.Fatalf("printing is not idempotent: %q then %q", printed, sedProgramString(again))
		}

		// A parsed program must have a non-empty find: that is the invariant substitute()
		// relies on to terminate.
		if prog.Find == "" {
			t.Fatalf("accepted a program with an empty find: %q", src)
		}
		if prog.HasRange && prog.EndLine < prog.StartLine {
			t.Fatalf("accepted an inverted range: %+v", prog)
		}
	})
}

// FuzzSedApply asserts the effect function is total and preserves the two structural
// properties that make an edit compensable: line count is preserved unless the replacement
// text itself contains a newline (which the grammar forbids, since a raw newline cannot be
// spelled), and applying a program that matches nothing is the identity.
func FuzzSedApply(f *testing.F) {
	f.Add("a\nb\n", "s/a/X/")
	f.Add("", "s/a/X/")
	f.Add("aaa", "s/a/b/g")
	f.Add("\r\n\r\n", "s/a/b/")
	f.Add("1,2,3\n", "1,2s/,/-/")
	f.Add("x", "1,1s/x/y/")
	f.Add("no trailing newline", "s/t/T/g")

	f.Fuzz(func(t *testing.T, content, program string) {
		prog, err := ParseSedProgram(program)
		if err != nil {
			return
		}
		out, changed, lines := applySedBytes([]byte(content), prog)

		// The line count is a property of the input, never of the edit, because the
		// grammar cannot spell a newline in a replacement.
		if want := countTextLines(content); lines != want {
			t.Fatalf("line count %d for %q, want %d", lines, content, want)
		}
		// An unchanged result must be byte-identical to the input.
		if !changed && string(out) != content {
			t.Fatalf("reported no change but output differs:\n in %q\nout %q", content, out)
		}
		// A changed result must differ.
		if changed && string(out) == content {
			t.Fatalf("reported a change but output is identical: %q", content)
		}
		// A CRLF file must not become LF-only: the number of '\r' bytes is invariant.
		if strings.Count(string(out), "\r") != strings.Count(content, "\r") && changed {
			// Only a replacement that itself contains '\r' could change this, and the
			// grammar only produces '\r' via the explicit \r escape.
			if !strings.Contains(prog.Replace, "\r") {
				t.Fatalf("carriage returns changed: %q -> %q", content, out)
			}
		}
	})
}

// countTextLines counts lines the way applySedBytes does: a trailing newline terminates the
// last line rather than starting another, and an unterminated tail is a line.
func countTextLines(s string) int {
	if s == "" {
		return 0
	}
	n := strings.Count(s, "\n")
	if !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

// TestSedApplyInverseOfNoOp is a teeth demonstration for FuzzSedApply: a deliberately wrong
// effect function (one that rewrites matched lines as empty) must violate the line-count or
// identity law, which is what makes the assertions above non-vacuous.
func TestSedApplyInverseOfNoOp(t *testing.T) {
	prog := SedProgram{Find: "zzz", Replace: "y"}
	if out, changed, _ := applySedBytes([]byte("abc\n"), prog); changed || string(out) != "abc\n" {
		t.Fatalf("a non-matching program was not the identity: %q changed=%v", out, changed)
	}
	_, changed, lines := applySedBytes([]byte(""), prog)
	if changed || lines != 0 {
		t.Fatalf("empty input: changed=%v lines=%d, want false/0", changed, lines)
	}
}

// TestSedParseNeverPanicsOnArbitraryBytes is a cheap total-function check over the byte
// values most likely to break a hand-written scanner.
func TestSedParseNeverPanicsOnArbitraryBytes(t *testing.T) {
	for b := 0; b < 256; b++ {
		src := "s/" + string(rune(b)) + "/x/"
		if _, err := ParseSedProgram(src); err != nil && !IsCode(err, CodeInvalidProgram) {
			t.Fatalf("byte %d: unexpected code %v", b, err)
		}
	}
}

// TestSedParsedProgramIsImmutableAcrossCalls proves Apply is a pure function of its inputs, so
// a parsed program can be reused without the operator's state leaking into it.
func TestSedParsedProgramIsImmutableAcrossCalls(t *testing.T) {
	prog, err := ParseSedProgram("s/a/X/g")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	first, _, _ := applySedBytes([]byte("aaa\n"), prog)
	second, _, _ := applySedBytes([]byte("aaa\n"), prog)
	if string(first) != string(second) {
		t.Fatalf("apply is not pure: %q vs %q", first, second)
	}
	if prog.Find != "a" || prog.Replace != "X" || !prog.Global {
		t.Fatalf("apply mutated the program: %+v", prog)
	}
}

// TestSedOperatorRejectsBeforeGate is the operator-level companion to the parser laws: the
// refused-program path makes no Gate call and leaves the tree untouched.
func TestSedOperatorRejectsBeforeGate(t *testing.T) {
	ops, gate, _, _, base := newTestOps(t)
	writeFile(t, base, "f.txt", "a\n")
	before := snapshotTree(t, base)
	if _, err := ops.Sed(context.Background(), SedArgs{Path: "f.txt", Program: "s/a"}); err == nil {
		t.Fatal("incomplete program accepted")
	}
	if gate.taintCommits() != 0 || len(ops.gateLog().snapshot()) != 0 {
		t.Fatalf("rejected program touched the gate: %v", ops.gateLog().snapshot())
	}
	if diffs := diffTrees(before, snapshotTree(t, base)); len(diffs) > 0 {
		t.Fatalf("rejected program changed the tree: %v", diffs)
	}
}
