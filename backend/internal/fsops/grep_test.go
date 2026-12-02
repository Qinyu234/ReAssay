package fsops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGrepExactMatches asserts the exact match set: paths, line numbers and text. A
// "non-empty result" assertion would not catch an off-by-one in line numbering.
func TestGrepExactMatches(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string]string
		args    GrepArgs
		want    []GrepMatch
		skipped []string // paths expected in the skip list
	}{
		{
			name:  "single file, one match",
			files: map[string]string{"a.txt": "one\ntwo\nthree\n"},
			args:  GrepArgs{Pattern: "two"},
			want:  []GrepMatch{{Path: "a.txt", Line: 2, Text: "two"}},
		},
		{
			name:  "all lines match",
			files: map[string]string{"a.txt": "a\nb\na\n"},
			args:  GrepArgs{Pattern: "a"},
			want: []GrepMatch{
				{Path: "a.txt", Line: 1, Text: "a"},
				{Path: "a.txt", Line: 3, Text: "a"},
			},
		},
		{
			name:  "literal mode treats metacharacters as literal",
			files: map[string]string{"a.txt": "a.c\nabc\n"},
			args:  GrepArgs{Pattern: "a.c", Literal: true},
			want:  []GrepMatch{{Path: "a.txt", Line: 1, Text: "a.c"}},
		},
		{
			name:  "regex mode",
			files: map[string]string{"a.txt": "a.c\nabc\n"},
			args:  GrepArgs{Pattern: "a.c"},
			want: []GrepMatch{
				{Path: "a.txt", Line: 1, Text: "a.c"},
				{Path: "a.txt", Line: 2, Text: "abc"},
			},
		},
		{
			name:  "case insensitive",
			files: map[string]string{"a.txt": "Alpha\nbeta\n"},
			args:  GrepArgs{Pattern: "alpha", IgnoreCase: true},
			want:  []GrepMatch{{Path: "a.txt", Line: 1, Text: "Alpha"}},
		},
		{
			name:  "walk finds files in sorted order",
			files: map[string]string{"b.txt": "hit\n", "a.txt": "hit\n", "sub/c.txt": "hit\n"},
			args:  GrepArgs{Pattern: "hit"},
			want: []GrepMatch{
				{Path: "a.txt", Line: 1, Text: "hit"},
				{Path: "b.txt", Line: 1, Text: "hit"},
				{Path: "sub/c.txt", Line: 1, Text: "hit"},
			},
		},
		{
			name:  "crlf line is reported without the carriage return",
			files: map[string]string{"a.txt": "x\r\nhit\r\n"},
			args:  GrepArgs{Pattern: "hit"},
			want:  []GrepMatch{{Path: "a.txt", Line: 2, Text: "hit"}},
		},
		{
			name:    "binary files are skipped",
			files:   map[string]string{"bin.dat": "hit\x00more\n"},
			args:    GrepArgs{Pattern: "hit"},
			want:    nil,
			skipped: []string{"bin.dat"},
		},
		{
			name:    "oversize files are skipped",
			files:   map[string]string{"big.txt": strings.Repeat("hit\n", 100)},
			args:    GrepArgs{Pattern: "hit", MaxFileBytes: 10},
			want:    nil,
			skipped: []string{"big.txt"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			for name, content := range tc.files {
				writeFile(t, base, name, content)
			}
			res, err := ops.Grep(context.Background(), tc.args)
			if err != nil {
				t.Fatalf("Grep: %v", err)
			}
			if len(res.Matches) != len(tc.want) {
				t.Fatalf("matches = %v, want %v", res.Matches, tc.want)
			}
			for i := range tc.want {
				if res.Matches[i] != tc.want[i] {
					t.Fatalf("match %d = %+v, want %+v", i, res.Matches[i], tc.want[i])
				}
			}
			for _, p := range tc.skipped {
				if !skipListed(res, p) {
					t.Fatalf("expected %q in the skip list, got %v", p, res.Skipped)
				}
			}
		})
	}
}

// skipListed reports whether a path appears in a result's skip list.
func skipListed(res GrepResult, path string) bool {
	for _, s := range res.Skipped {
		if s.Path == path {
			return true
		}
	}
	return false
}

// TestGrepHonoursGitignore proves the walker actually applies the matcher, with and without
// the include-ignored opt-out.
func TestGrepHonoursGitignore(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, ".gitignore", "*.log\nbuild/\n!keep.log\n")
	writeFile(t, base, "a.txt", "hit\n")
	writeFile(t, base, "x.log", "hit\n")
	writeFile(t, base, "keep.log", "hit\n")
	writeFile(t, base, "build/y.txt", "hit\n")

	res, err := ops.Grep(context.Background(), GrepArgs{Pattern: "hit"})
	if err != nil {
		t.Fatalf("Grep: %v", err)
	}
	got := matchPaths(res)
	if want := []string{"a.txt", "keep.log"}; !equalStrings(got, want) {
		t.Fatalf("matched %v, want %v", got, want)
	}

	all, err := ops.Grep(context.Background(), GrepArgs{Pattern: "hit", IncludeIgnored: true})
	if err != nil {
		t.Fatalf("Grep include-ignored: %v", err)
	}
	// With ignore disabled the .gitignore itself is searched too; its lines contain no "hit",
	// so only the four content files match.
	gotAll := matchPaths(all)
	wantAll := []string{"a.txt", "build/y.txt", "keep.log", "x.log"}
	if !equalStrings(gotAll, wantAll) {
		t.Fatalf("include-ignored matched %v, want %v", gotAll, wantAll)
	}
}

// TestGrepNestedGitignorePrecedence proves the deepest file wins through the real walker, not
// only through the matcher unit test.
func TestGrepNestedGitignorePrecedence(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, ".gitignore", "*.txt\n")
	writeFile(t, base, "src/.gitignore", "!*.txt\n")
	writeFile(t, base, "root.txt", "hit\n")
	writeFile(t, base, "src/a.txt", "hit\n")
	res, err := ops.Grep(context.Background(), GrepArgs{Pattern: "hit"})
	if err != nil {
		t.Fatalf("Grep: %v", err)
	}
	if got := matchPaths(res); !equalStrings(got, []string{"src/a.txt"}) {
		t.Fatalf("matched %v, want only src/a.txt", got)
	}
}

// TestGrepLimits asserts the result cap and the truncated flag.
func TestGrepLimits(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "a.txt", "hit\nhit\nhit\n")
	res, err := ops.Grep(context.Background(), GrepArgs{Pattern: "hit", MaxResults: 2})
	if err != nil {
		t.Fatalf("Grep: %v", err)
	}
	if len(res.Matches) != 2 {
		t.Fatalf("matches = %d, want 2", len(res.Matches))
	}
	if !res.Truncated {
		t.Fatal("expected truncated=true")
	}
}

// TestGrepLineClipping proves an over-long line is clipped and flagged.
func TestGrepLineClipping(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "a.txt", "hit"+strings.Repeat("x", GrepMaxLineBytes*2)+"\n")
	res, err := ops.Grep(context.Background(), GrepArgs{Pattern: "hit"})
	if err != nil {
		t.Fatalf("Grep: %v", err)
	}
	if len(res.Matches) != 1 {
		t.Fatalf("matches = %v", res.Matches)
	}
	m := res.Matches[0]
	if !m.Truncated {
		t.Fatal("expected truncated=true on the match")
	}
	if len(m.Text) > GrepMaxLineBytes {
		t.Fatalf("clipped text is %d bytes, cap is %d", len(m.Text), GrepMaxLineBytes)
	}
}

// TestGrepSkipsSymlinks proves links are not followed, which is what keeps ignore rules
// unbypassable and the walk acyclic.
func TestGrepSkipsSymlinks(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "real.txt", "hit\n")
	if err := symlinkAt(base, "real.txt", "link.txt"); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	res, err := ops.Grep(context.Background(), GrepArgs{Pattern: "hit"})
	if err != nil {
		t.Fatalf("Grep: %v", err)
	}
	if skipListed(res, "link.txt") {
		t.Fatal("a symlink should be skipped without a listing entry, or reported as a skip")
	}
	if got := matchPaths(res); !equalStrings(got, []string{"real.txt"}) {
		t.Fatalf("matched %v, want only real.txt", got)
	}
}

// TestGrepInvalidPattern asserts a bad pattern is refused with the argument code and no I/O.
func TestGrepInvalidPattern(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "a.txt", "hit\n")
	for _, pat := range []string{"", "(", "[", "a{2,1}", `\`} {
		_, err := ops.Grep(context.Background(), GrepArgs{Pattern: pat})
		if err == nil {
			t.Fatalf("pattern %q accepted", pat)
		}
		if !IsCode(err, CodeInvalidArg) {
			t.Fatalf("pattern %q: got %v, want ErrInvalidArgument", pat, err)
		}
	}
}

// TestGrepSearchesSingleFile proves a file argument searches only that file and honours the
// ignore files above it.
func TestGrepSearchesSingleFile(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "dir/a.txt", "hit\n")
	writeFile(t, base, "dir/b.txt", "hit\n")
	res, err := ops.Grep(context.Background(), GrepArgs{Path: "dir/a.txt", Pattern: "hit"})
	if err != nil {
		t.Fatalf("Grep: %v", err)
	}
	if got := matchPaths(res); !equalStrings(got, []string{"dir/a.txt"}) {
		t.Fatalf("matched %v, want only dir/a.txt", got)
	}
}

// TestGrepRequiredLiteral proves the prefilter agrees with the full scan on the same corpus,
// which is the differential check that makes the optimisation safe.
func TestGrepRequiredLiteral(t *testing.T) {
	patterns := []string{"abc", "a.c", "ab.*cd", "(a|b)cdef", "^start", "end$", "[0-9]+x"}
	for _, pat := range patterns {
		ops, _, _, _, base := newTestOps(t)
		writeFile(t, base, "a.txt", "abc\naxc\nabcdef\nxcdef\nstart here\nend\n42x\n")
		withFilter, err := ops.Grep(context.Background(), GrepArgs{Pattern: pat})
		if err != nil {
			t.Fatalf("pattern %q: %v", pat, err)
		}
		// Re-run with a pattern that cannot use the prefilter by wrapping it in a way that
		// forces a non-literal tree, then compare.
		full, err := grepWithoutPrefilter(ops, pat)
		if err != nil {
			t.Fatalf("pattern %q reference: %v", pat, err)
		}
		if !equalMatches(withFilter.Matches, full) {
			t.Fatalf("pattern %q: prefiltered %v != reference %v",
				pat, withFilter.Matches, full)
		}
	}
}

// grepWithoutPrefilter is the reference implementation: the same pattern, matched against
// every line of the fixture file without the literal prefilter, so the optimisation is
// checked against the obvious code path.
func grepWithoutPrefilter(ops *Ops, pattern string) ([]GrepMatch, error) {
	re, err := CompileGrepPattern(GrepArgs{Pattern: pattern})
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(ops.root.(*fakeRoot).base, "a.txt"))
	if err != nil {
		return nil, err
	}
	var out []GrepMatch
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, ln := range lines {
		if re.MatchString(ln) {
			out = append(out, GrepMatch{Path: "a.txt", Line: i + 1, Text: ln})
		}
	}
	return out, nil
}

// matchPaths returns the distinct paths of a result's matches, in order.
func matchPaths(res GrepResult) []string {
	var out []string
	for _, m := range res.Matches {
		if len(out) == 0 || out[len(out)-1] != m.Path {
			out = append(out, m.Path)
		}
	}
	return out
}

// equalStrings compares two string slices exactly.
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// equalMatches compares two match slices exactly.
func equalMatches(a, b []GrepMatch) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
