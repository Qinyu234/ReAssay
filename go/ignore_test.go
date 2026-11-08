package main

import "testing"

func TestIgnorePatterns(t *testing.T) {
	rules := parseIgnore("", ""+
		"# comment\n"+
		"build/\n"+
		"*.log\n"+
		"!keep.log\n"+
		"/top.txt\n"+
		"docs/**/draft.md\n"+
		"a?c.md\n"+
		"\n")
	cases := []struct {
		path  string
		isDir bool
		want  bool
	}{
		{"build", true, true},
		{"build/x.go", false, false}, // the file rule is about the directory
		{"debug.log", false, true},
		{"keep.log", false, false},
		{"sub/debug.log", false, true},
		{"top.txt", false, true},
		{"nested/top.txt", false, false},
		{"docs/draft.md", false, true},
		{"docs/a/b/draft.md", false, true},
		{"abc.md", false, true},
		{"abbc.md", false, false},
		{"main.go", false, false},
	}
	for _, tc := range cases {
		if got := ignored(rules, tc.path, tc.isDir); got != tc.want {
			t.Errorf("ignored(%q, dir=%v) = %v, want %v", tc.path, tc.isDir, got, tc.want)
		}
	}
}

func TestIgnoredTreeCoversParents(t *testing.T) {
	rules := parseIgnore("", "build/\n")
	if !ignoredTree(rules, "build/deep/out.go") {
		t.Fatal("a file under an ignored directory must be ignored")
	}
	if ignoredTree(rules, "build.go") {
		t.Fatal("a sibling file must not be ignored")
	}
}

func TestNestedIgnoreRulesApplyBelowTheirDirectory(t *testing.T) {
	rules := parseIgnore("pkg", "*.tmp\n")
	if !ignored(rules, "pkg/x.tmp", false) {
		t.Fatal("a nested rule must cover its own directory")
	}
	if ignored(rules, "other/x.tmp", false) {
		t.Fatal("a nested rule must not reach a sibling directory")
	}
	if ignored(rules, "pkg", true) {
		t.Fatal("a nested rule must not ignore the directory it lives in")
	}
}

func TestMatchGlobHandlesDoubleStar(t *testing.T) {
	cases := []struct {
		pattern, name string
		want          bool
	}{
		{"**/x.md", "x.md", true},
		{"**/x.md", "a/b/x.md", true},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/b", true},
		{"a/**", "a/x/y", true},
		{"a/*", "a/x/y", false},
	}
	for _, tc := range cases {
		if got := matchGlob(tc.pattern, tc.name); got != tc.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}
