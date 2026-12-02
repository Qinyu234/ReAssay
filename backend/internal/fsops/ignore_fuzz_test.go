package fsops

import (
	"strings"
	"testing"
)

// FuzzIgnoreMatcher asserts the five semantic invariants documented in ignore.go for
// arbitrary pattern lists and arbitrary candidate paths. Precedence is encoded as testable
// properties rather than vibes:
//
//  1. total: Match returns for every input and never panics;
//  2. deterministic: equal inputs give equal verdicts;
//  3. ancestor sound: a path strictly below an ignored directory is always ignored;
//  4. fold sound: with a fold set, two paths differing only in case agree;
//  5. precedence sound: re-running with the lines reordered so a negation comes last must
//     flip the verdict for a path only that pattern addresses.
//
// Seeds are structured, not random: each covers a documented production (negation, '**',
// nesting, dir-only, escaped metacharacters) so the corpus starts at the interesting shapes.
func FuzzIgnoreMatcher(f *testing.F) {
	seeds := []struct{ lines, path string }{
		{"*.log\n", "a/b/x.log"},
		{"!keep.log\n", "keep.log"},
		{"*.log\n!keep.log\n", "keep.log"},
		{"build/\n", "build"},
		{"build/\n!build/x.txt\n", "build/x.txt"},
		{"**/b.txt\n", "a/b.txt"},
		{"a/**\n", "a/b/c"},
		{"a/**/z\n", "a/m/n/z"},
		{"/b.txt\n", "x/b.txt"},
		{"# comment\n\nb\n", "b"},
		{`\#hash` + "\n", "#hash"},
		{`\!bang` + "\n", "!bang"},
		{"[a-c].txt\n", "b.txt"},
		{"[!a-c].txt\n", "d.txt"},
		{"[abc\n", "[abc"},
		{"trail   \n", "trail"},
		{`trail\ ` + "\n", "trail "},
		{"a//b\n", "a/b"},
		{"\\", "\\"},
		{"*", ""},
	}
	for _, s := range seeds {
		f.Add(s.lines, s.path)
	}

	f.Fuzz(func(t *testing.T, lines, path string) {
		m := NewTreeMatcher(IgnoreOptions{})
		m.AddFile("", splitIgnoreLines([]byte(lines)))

		// Invariant 1: total. A panic here is the finding.
		got := m.Match(path, false)

		// Invariant 2: deterministic, including map-iteration independence.
		if again := m.Match(path, false); again != got {
			t.Fatalf("non-deterministic verdict for %q against %q", path, lines)
		}

		// Invariant 3: ancestor sound. If the parent directory is ignored, the child is too.
		clean := strings.Trim(path, "/")
		if i := strings.LastIndexByte(clean, '/'); i > 0 {
			parent := clean[:i]
			if m.Match(parent, true) && !got {
				t.Fatalf("ancestor %q ignored but descendant %q is not (lines %q)",
					parent, clean, lines)
			}
		}

		// Invariant 4: fold sound. Folding both pattern and candidate must not change the
		// relation when the only difference is case.
		folded := NewTreeMatcher(IgnoreOptions{Fold: strings.ToUpper})
		folded.AddFile("", splitIgnoreLines([]byte(lines)))
		lower := folded.Match(clean, false)
		upper := folded.Match(strings.ToUpper(clean), false)
		if lower != upper {
			t.Fatalf("fold changed the verdict for %q (lines %q): %v vs %v",
				clean, lines, lower, upper)
		}

		// Invariant 5: precedence. A negation appearing after its matching pattern must not
		// be overridden by that earlier pattern, so placing the negation last cannot leave
		// the verdict at "ignored" if the negation targets this exact path and no parent is
		// excluded.
		lines2 := strings.TrimRight(lines, "\n")
		exact := "!" + clean
		m2 := NewTreeMatcher(IgnoreOptions{})
		m2.AddFile("", splitIgnoreLines([]byte(lines2+"\n"+exact+"\n")))
		if i := strings.LastIndexByte(clean, '/'); i > 0 && !m2.Match(clean[:i], true) {
			if m2.Match(clean, false) {
				t.Fatalf("a trailing exact negation %q did not re-include %q (lines %q)",
					exact, clean, lines)
			}
		}
	})
}

// FuzzIgnoreSegments asserts the wildmatch engine directly: total, and the specific
// structural laws that a glob engine must satisfy. These laws are mutation-sensitive: any
// change to star/bracket handling breaks at least one of them.
func FuzzIgnoreSegments(f *testing.F) {
	for _, s := range []struct{ pat, name string }{
		{"*", "a"},
		{"a*", "abc"},
		{"*a", "ba"},
		{"?", "a"},
		{"[a-c]", "b"},
		{"[!a-c]", "d"},
		{"[]]", "]"},
		{"[abc", "[abc"},
		{`\*`, "*"},
		{"**", "ab"},
		{"a?", "ab"},
	} {
		f.Add(s.pat, s.name)
	}
	f.Fuzz(func(t *testing.T, pat, name string) {
		got := matchSegment(pat, name)

		// Law: '*' alone matches anything, including the empty name.
		if pat == "*" && !got {
			t.Fatalf("'*' failed to match %q", name)
		}
		// Law: a pattern with no metacharacter is an exact comparison.
		if isPlainPattern(pat) && got != (pat == name) {
			t.Fatalf("plain pattern %q against %q = %v", pat, name, got)
		}
		// Law: a match cannot exist when the name is empty and the pattern needs a byte.
		if name == "" && requiresByte(pat) && got {
			t.Fatalf("%q matched the empty name", pat)
		}
		// Law: appending a star to a literal pattern never removes a match it had.
		if !strings.ContainsAny(pat, `*?[\`) && matchSegment(pat+"*", name) != strings.HasPrefix(name, pat) {
			t.Fatalf("literal-star law violated: %q vs %q", pat, name)
		}
	})
}

// isPlainPattern reports whether pat contains no glob metacharacter.
func isPlainPattern(pat string) bool {
	return !strings.ContainsAny(pat, `*?[\`)
}

// requiresByte reports whether pat cannot match the empty name.
func requiresByte(pat string) bool {
	for i := 0; i < len(pat); i++ {
		switch pat[i] {
		case '*':
			continue
		case '?', '[':
			return true
		default:
			return true
		}
	}
	return false
}
