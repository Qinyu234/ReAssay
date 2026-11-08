package main

import (
	"strings"
	"testing"
)

// TestGrepFindsLinesWithPaths: a search answer is a path and a line number, so the
// caller can read the file instead of the result.
func TestGrepFindsLinesWithPaths(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{
		"a.md":     "alpha\nneedle here\n",
		"src/b.go": "package b\n// needle too\n",
	})
	grantManifest(t, server, "grep@v1")

	out := runText(t, server, `grep needle`)
	if out.Effect != EffectOK {
		t.Fatalf("grep must run, got %+v", out)
	}
	got := string(out.Out)
	for _, want := range []string{"a.md:2:needle here", "src/b.go:2:// needle too"} {
		if !strings.Contains(got, want) {
			t.Fatalf("grep must report %q, got %q", want, got)
		}
	}
}

func TestGrepRestrictsToAPath(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{
		"a.md":     "needle\n",
		"src/b.go": "needle\n",
	})
	grantManifest(t, server, "grep@v1")

	out := runText(t, server, `grep needle src`)
	if got := string(out.Out); strings.Contains(got, "a.md") || !strings.Contains(got, "src/b.go") {
		t.Fatalf("grep src must only report under src, got %q", got)
	}
}

// TestGrepRefusesABadPatternAtTheDoor: a pattern that cannot compile is a bad
// instruction, so it is refused before anything is recorded or run.
func TestGrepRefusesABadPatternAtTheDoor(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "grep@v1")
	before := len(server.Journal.Commands())

	if _, err := server.Admit(`grep "["`); err == nil {
		t.Fatal("an uncompilable pattern must be refused at the door")
	}
	if after := len(server.Journal.Commands()); after != before {
		t.Fatalf("a refused pattern must record nothing, %d -> %d", before, after)
	}
}

// TestGlobMatchesPaths is the other half of finding things: a pattern over names,
// not over contents.
func TestGlobMatchesPaths(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{
		"a.go":          "package a\n",
		"pkg/deep/b.go": "package deep\n",
		"pkg/c.md":      "text\n",
	})
	grantManifest(t, server, "glob@v1")

	out := runText(t, server, `glob **/*.go`)
	if out.Effect != EffectOK {
		t.Fatalf("glob must run, got %+v", out)
	}
	got := string(out.Out)
	if !strings.Contains(got, "a.go") || !strings.Contains(got, "pkg/deep/b.go") {
		t.Fatalf("glob must match at any depth, got %q", got)
	}
	if strings.Contains(got, "c.md") {
		t.Fatalf("glob **/*.go must not report a .md file, got %q", got)
	}
}

// TestReadPagesByLines: offset and limit are real now, because the 4 KiB cap
// makes "read the whole file" a lie for anything big.
func TestReadPagesByLines(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "one\ntwo\nthree\nfour\n"})
	grantManifest(t, server, "read@v1")

	out := runText(t, server, `read a.md 2 2`)
	if got := string(out.Out); got != "v1:two\nthree\n" {
		t.Fatalf("read 2 2 must return lines two and three, got %q", got)
	}
	zero := runText(t, server, `read a.md 2 0`)
	if got := string(zero.Out); got != "v1:" {
		t.Fatalf("limit 0 must return nothing, got %q", got)
	}
}

// TestObservationIsCappedAtFourKiB: the store may hold a megabyte, the caller
// gets four kilobytes and a marker that says so.
func TestObservationIsCappedAtFourKiB(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "write@v1")
	grantManifest(t, server, "read@v1")

	body := strings.Repeat("line of text\n", 500) // ~6.5 KiB
	if out := runText(t, server, `write big.md "`+strings.ReplaceAll(body, "\n", `\n`)+`"`); out.Effect != EffectOK {
		t.Fatalf("write must succeed, got %+v", out)
	}
	out := runText(t, server, `read big.md`)
	if len(out.Out) > maxResultBytes+128 {
		t.Fatalf("an observation must be capped near %d bytes, got %d", maxResultBytes, len(out.Out))
	}
	if !strings.Contains(string(out.Out), "truncated") {
		t.Fatalf("a clipped answer must say it was clipped, got %q", string(out.Out[len(out.Out)-80:]))
	}
}
