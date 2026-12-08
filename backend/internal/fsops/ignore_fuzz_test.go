package fsops

import (
	"strings"
	"testing"
)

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

		got := m.Match(path, false)

		if again := m.Match(path, false); again != got {
			t.Fatalf("non-deterministic verdict for %q against %q", path, lines)
		}

		clean := strings.Trim(path, "/")
		if i := strings.LastIndexByte(clean, '/'); i > 0 {
			parent := clean[:i]
			if m.Match(parent, true) && !got {
				t.Fatalf("ancestor %q ignored but descendant %q is not (lines %q)",
					parent, clean, lines)
			}
		}

		folded := NewTreeMatcher(IgnoreOptions{Fold: strings.ToUpper})
		folded.AddFile("", splitIgnoreLines([]byte(lines)))
		lower := folded.Match(clean, false)
		upper := folded.Match(strings.ToUpper(clean), false)
		if lower != upper {
			t.Fatalf("fold changed the verdict for %q (lines %q): %v vs %v",
				clean, lines, lower, upper)
		}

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

		if pat == "*" && !got {
			t.Fatalf("'*' failed to match %q", name)
		}

		if isPlainPattern(pat) && got != (pat == name) {
			t.Fatalf("plain pattern %q against %q = %v", pat, name, got)
		}

		if name == "" && requiresByte(pat) && got {
			t.Fatalf("%q matched the empty name", pat)
		}

		if !strings.ContainsAny(pat, `*?[\`) && matchSegment(pat+"*", name) != strings.HasPrefix(name, pat) {
			t.Fatalf("literal-star law violated: %q vs %q", pat, name)
		}
	})
}

func isPlainPattern(pat string) bool {
	return !strings.ContainsAny(pat, `*?[\`)
}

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
