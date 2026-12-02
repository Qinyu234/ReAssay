package fsops

import (
	"strings"
	"testing"
)

// TestIgnoreWildmatch pins the wildmatch engine's behaviour on the cases that distinguish a
// real wildmatch port from a naive glob. Each row is (pattern, name, want).
func TestIgnoreWildmatch(t *testing.T) {
	cases := []struct {
		pat, name string
		want      bool
	}{
		{"*", "abc", true},
		{"*", "", true},
		{"a*", "abc", true},
		{"a*", "bac", false},
		{"*c", "abc", true},
		{"*b*", "abc", true},
		{"a*c", "ac", true},
		{"a*c", "abbc", true},
		{"?", "a", true},
		{"?", "", false},
		{"?", "ab", false},
		{"a?c", "abc", true},
		{"a?c", "ac", false},
		{"[abc]", "b", true},
		{"[abc]", "d", false},
		{"[a-c]", "b", true},
		{"[a-c]", "d", false},
		{"[!a-c]", "d", true},
		{"[!a-c]", "b", false},
		{"[^a-c]", "d", true},
		{"[]]", "]", true},     // ']' first in body is literal
		{"[!]]", "a", true},    // negated literal ']'
		{"[abc", "[abc", true}, // unterminated is a literal '['
		{"*[abc", "x[abc", true},
		{`\*`, "*", true}, // escaped star is literal
		{`\*`, "a", false},
		{`\?`, "?", true},
		{`a\*b`, "a*b", true},
		{"", "", true},
		{"**", "abc", true}, // '**' inside one component behaves as '*'
	}
	for _, tc := range cases {
		t.Run(tc.pat+"/"+tc.name, func(t *testing.T) {
			if got := matchSegment(tc.pat, tc.name); got != tc.want {
				t.Fatalf("matchSegment(%q, %q) = %v, want %v", tc.pat, tc.name, got, tc.want)
			}
		})
	}
}

// TestIgnoreSemantics pins the documented priority rules of research item 19 as one table:
// anchoring, dir-only, negation, and '**' placement.
func TestIgnoreSemantics(t *testing.T) {
	cases := []struct {
		name    string
		lines   []string
		path    string
		isDir   bool
		ignored bool
	}{
		// Rule 1: comments, blanks, escaped hashes.
		{"comment ignored", []string{"# comment", "b"}, "b", false, true},
		{"blank ignored", []string{"", "b"}, "b", false, true},
		{"escaped hash is a name", []string{`\#x`}, "#x", false, true},
		{"hash name not matched by comment", []string{`\#x`}, "y", false, false},
		// Rule 2: negation and dir-only.
		{"negation re-includes", []string{"*.log", "!keep.log"}, "keep.log", false, false},
		{"negation after match wins", []string{"!keep.log", "*.log"}, "keep.log", false, true},
		{"dir only does not match file", []string{"build/"}, "build", false, false},
		{"dir only matches dir", []string{"build/"}, "build", true, true},
		// Rule 3: anchoring.
		{"basename matches at depth", []string{"b.txt"}, "x/y/b.txt", false, true},
		{"anchored matches only at root", []string{"/b.txt"}, "x/y/b.txt", false, false},
		{"anchored matches at root", []string{"/b.txt"}, "b.txt", false, true},
		{"slash anchors", []string{"x/b.txt"}, "x/b.txt", false, true},
		{"slash anchored does not match deeper", []string{"x/b.txt"}, "a/x/b.txt", false, false},
		// Rule 4: '**'.
		{"leading double star", []string{"**/b.txt"}, "a/b.txt", false, true},
		{"leading double star at root", []string{"**/b.txt"}, "b.txt", false, true},
		{"trailing double star", []string{"a/**"}, "a/b/c", false, true},
		{"trailing double star matches a itself", []string{"a/**"}, "a", false, false},
		{"middle double star", []string{"a/**/z"}, "a/b/c/z", false, true},
		{"middle double star zero dirs", []string{"a/**/z"}, "a/z", false, true},
		{"middle double star one dir", []string{"a/**/z"}, "a/b/z", false, true},
		// Trailing spaces.
		{"trailing spaces trimmed", []string{"b   "}, "b", false, true},
		{"escaped trailing space kept", []string{`b\ `}, "b ", false, true},
		{"escaped trailing space not plain", []string{`b\ `}, "b", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewTreeMatcher(IgnoreOptions{})
			m.AddFile("", tc.lines)
			if got := m.Match(tc.path, tc.isDir); got != tc.ignored {
				t.Fatalf("%q against %q (dir=%v) = %v, want %v",
					tc.lines, tc.path, tc.isDir, got, tc.ignored)
			}
		})
	}
}

// TestIgnorePrecedence is rule 5 as a property: the deepest file wins, and the last line in a
// file wins. Both directions are covered so an implementation that only handles one dies.
func TestIgnorePrecedence(t *testing.T) {
	cases := []struct {
		name  string
		files map[string][]string
		path  string
		want  bool
	}{
		{
			name: "deeper file wins over shallower",
			files: map[string][]string{
				"":    {"*.txt"},
				"src": {"!keep.txt"},
			},
			path: "src/keep.txt",
			want: false,
		},
		{
			name: "shallower ignored but deeper re-ignores",
			files: map[string][]string{
				"":    {"!*.txt"},
				"src": {"*.txt"},
			},
			path: "src/keep.txt",
			want: true,
		},
		{
			name: "last line in one file wins",
			files: map[string][]string{
				"": {"!a.txt", "a.txt"},
			},
			path: "a.txt",
			want: true,
		},
		{
			name: "last line negates",
			files: map[string][]string{
				"": {"a.txt", "!a.txt"},
			},
			path: "a.txt",
			want: false,
		},
		{
			name: "deep file does not affect a sibling subtree",
			files: map[string][]string{
				"a": {"*.txt"},
			},
			path: "b/x.txt",
			want: false,
		},
		{
			name: "nested file applies below itself only",
			files: map[string][]string{
				"a/b": {"*.txt"},
			},
			path: "a/b/c/x.txt",
			want: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewTreeMatcher(IgnoreOptions{})
			for dir, lines := range tc.files {
				m.AddFile(dir, lines)
			}
			if got := m.Match(tc.path, false); got != tc.want {
				t.Fatalf("%q = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

// TestIgnoreAncestorExclusion is rule 6: a file under an ignored directory stays ignored even
// when a deeper file or a later negation tries to re-include it. This is the property no flat
// pattern list can express, so it gets its own test with the adversarial shapes. A false row is
// included deliberately: it proves the contrast that a negation still works when only the file
// (not its parent directory) matched.
func TestIgnoreAncestorExclusion(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string][]string
		path    string
		isDir   bool
		ignored bool
	}{
		{
			name:    "negation below an ignored dir cannot re-include",
			files:   map[string][]string{"": {"build/"}, "build": {"!keep.txt"}},
			path:    "build/keep.txt",
			ignored: true,
		},
		{
			name:    "negation in the same file cannot re-include",
			files:   map[string][]string{"": {"build/", "!build/keep.txt"}},
			path:    "build/keep.txt",
			ignored: true,
		},
		{
			name:    "double-star ignore excludes descendants",
			files:   map[string][]string{"": {"a/**"}},
			path:    "a/b/c.txt",
			ignored: true,
		},
		{
			name:    "the ignored directory itself is ignored",
			files:   map[string][]string{"": {"build/"}},
			path:    "build",
			isDir:   true,
			ignored: true,
		},
		{
			name:    "a sibling directory is unaffected",
			files:   map[string][]string{"": {"build/"}},
			path:    "src/keep.txt",
			ignored: false,
		},
		{
			name:    "a file matched by a glob (parent not excluded) can be negated",
			files:   map[string][]string{"": {"*.log"}, "sub": {"!x.log"}},
			path:    "sub/x.log",
			ignored: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := NewTreeMatcher(IgnoreOptions{})
			for dir, lines := range tc.files {
				m.AddFile(dir, lines)
			}
			if got := m.Match(tc.path, tc.isDir); got != tc.ignored {
				t.Fatalf("%q = %v, want %v", tc.path, got, tc.ignored)
			}
		})
	}
}

// TestIgnoreCaseFolding proves the fold hook is applied to both pattern and candidate, and
// that a nil fold is case-sensitive. It also demonstrates the mutation-sensitive inverse: with
// a fold set, a folded and an unfolded spelling must give the same verdict.
func TestIgnoreCaseFolding(t *testing.T) {
	fold := strings.ToUpper
	t.Run("folded pattern matches mixed-case path", func(t *testing.T) {
		m := NewTreeMatcher(IgnoreOptions{Fold: fold})
		m.AddFile("", []string{"*.LOG"})
		if !m.Match("x/y/App.log", false) {
			t.Fatal("folded pattern did not match")
		}
	})
	t.Run("nil fold is case-sensitive", func(t *testing.T) {
		m := NewTreeMatcher(IgnoreOptions{})
		m.AddFile("", []string{"*.LOG"})
		if m.Match("x/y/App.log", false) {
			t.Fatal("case-sensitive matcher matched a lowercase name")
		}
		if !m.Match("x/y/App.LOG", false) {
			t.Fatal("case-sensitive matcher missed an exact-case name")
		}
	})
	t.Run("fold is applied to directory prefixes too", func(t *testing.T) {
		m := NewTreeMatcher(IgnoreOptions{Fold: fold})
		m.AddFile("SRC", []string{"*.txt"})
		if !m.Match("src/a.txt", false) {
			t.Fatal("folded directory prefix did not match")
		}
	})
}

// TestIgnoreLoadDirThroughGate proves the loader reads .gitignore through the Gate and that a
// missing file is not an error.
func TestIgnoreLoadDirThroughGate(t *testing.T) {
	ops, gate, _, _, base := newTestOps(t)
	writeFile(t, base, ".gitignore", "*.tmp\n")
	writeFile(t, base, "sub/.gitignore", "!keep.tmp\n")
	writeFile(t, base, "x.tmp", "x")
	writeFile(t, base, "sub/keep.tmp", "k")

	m := NewTreeMatcher(IgnoreOptions{Loader: ops})
	if err := m.LoadDir(""); err != nil {
		t.Fatalf("LoadDir root: %v", err)
	}
	if err := m.LoadDir("sub"); err != nil {
		t.Fatalf("LoadDir sub: %v", err)
	}
	if !m.Match("x.tmp", false) {
		t.Fatal("root pattern did not apply")
	}
	if m.Match("sub/keep.tmp", false) {
		t.Fatal("deeper negation did not apply")
	}
	if gate.taintCommits() < 2 {
		t.Fatalf("ignore files were not read through the Gate: %d commits", gate.taintCommits())
	}
	gateBeforeBytes(t, ops.gateLog())
}

// TestIgnoreMissingFileIsNotAnError proves LoadDir tolerates a directory with no ignore file.
func TestIgnoreMissingFileIsNotAnError(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	mkdirAll(t, base, "d")
	m := NewTreeMatcher(IgnoreOptions{Loader: ops})
	if err := m.LoadDir("d"); err != nil {
		t.Fatalf("LoadDir on a directory with no .gitignore: %v", err)
	}
	if m.Match("d/anything", false) {
		t.Fatal("an empty matcher ignored a path")
	}
}

// TestIgnoreFileLineSplitting covers BOM handling, CRLF, and the trailing empty element.
func TestIgnoreFileLineSplitting(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single", "a\n", []string{"a"}},
		{"no trailing newline", "a", []string{"a"}},
		{"crlf", "a\r\nb\r\n", []string{"a", "b"}},
		{"bom", "\ufeffa\n", []string{"a"}},
		{"blank middle preserved", "a\n\nb\n", []string{"a", "", "b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitIgnoreLines([]byte(tc.in))
			if len(got) != len(tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("line %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

// TestNopMatcherIgnoresNothing pins the no-ignore matcher.
func TestNopMatcherIgnoresNothing(t *testing.T) {
	var m IgnoreMatcher = NopMatcher{}
	for _, p := range []string{"a", "a/b", ".git/config", "x/y/z.txt"} {
		if m.Match(p, false) || m.Match(p, true) {
			t.Fatalf("NopMatcher ignored %q", p)
		}
	}
}
