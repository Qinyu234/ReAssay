package fsops

import (
	"context"
	"strings"
	"testing"
)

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

		for i := 0; i < len(s); i++ {
			f.Add(s[:i] + s[i+1:])
		}
	}

	const canonical = "1,3s/a/b/g"
	for i := 0; i < len(canonical); i++ {
		for _, c := range []byte{'s', '/', 'g', ',', '0', '9', '\\', '!', '\n', ' '} {
			mutated := []byte(canonical)
			mutated[i] = c
			f.Add(string(mutated))
		}
	}

	f.Fuzz(func(t *testing.T, src string) {

		prog, err := ParseSedProgram(src)
		if err != nil {

			if !IsCode(err, CodeInvalidProgram) {
				t.Fatalf("rejection carried code %v, want ErrInvalidProgram", err)
			}
			if prog != (SedProgram{}) {
				t.Fatalf("rejected program returned a non-zero AST: %+v", prog)
			}
			return
		}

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

		if prog.Find == "" {
			t.Fatalf("accepted a program with an empty find: %q", src)
		}
		if prog.HasRange && prog.EndLine < prog.StartLine {
			t.Fatalf("accepted an inverted range: %+v", prog)
		}
	})
}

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

		if want := countTextLines(content); lines != want {
			t.Fatalf("line count %d for %q, want %d", lines, content, want)
		}

		if !changed && string(out) != content {
			t.Fatalf("reported no change but output differs:\n in %q\nout %q", content, out)
		}

		if changed && string(out) == content {
			t.Fatalf("reported a change but output is identical: %q", content)
		}

		if strings.Count(string(out), "\r") != strings.Count(content, "\r") && changed {

			if !strings.Contains(prog.Replace, "\r") {
				t.Fatalf("carriage returns changed: %q -> %q", content, out)
			}
		}
	})
}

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

func TestSedParseNeverPanicsOnArbitraryBytes(t *testing.T) {
	for b := 0; b < 256; b++ {
		src := "s/" + string(rune(b)) + "/x/"
		if _, err := ParseSedProgram(src); err != nil && !IsCode(err, CodeInvalidProgram) {
			t.Fatalf("byte %d: unexpected code %v", b, err)
		}
	}
}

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
