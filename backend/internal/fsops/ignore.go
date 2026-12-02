package fsops

import "strings"

// This file defines the .gitignore matcher's public shape and its precedence
// engine.
//
// # Provenance and the integration swap
//
// docs/research/filesystem_tools.md item 19 concludes WRAP: go-git v6
// plumbing/format/gitignore is a port of canonical git wildmatch.c (tag v2.54.0)
// and its Pattern/Scope half is a pure function of []string components, so it is the
// right matcher at integration -- vendored, to avoid the beta module graph. It cannot
// be adopted today: this package is stdlib-only and go.mod is not ours to edit. This
// file is therefore a from-scratch implementation of the same documented semantics,
// kept behind IgnoreMatcher so the swap is one constructor change in grep.go.
//
// # Semantics implemented (each rule traced to item 19 / gitignore(5))
//
//  1. A blank line matches nothing; a line whose first unescaped character is '#' is
//     a comment; trailing spaces are ignored unless escaped; a leading '\' escapes
//     '#' and '!'.
//  2. A leading '!' negates; a trailing '/' restricts to directories.
//  3. A slash anywhere but the trailing position anchors the pattern to the ignore
//     file's directory; otherwise it matches a basename at any depth below it.
//  4. '*', '?' and '[...]' match within one component; '**' spans components.
//  5. Precedence: the deepest ignore file wins; within one file the last matching
//     line wins.
//  6. A path cannot be re-included if a parent directory is excluded. Enforced
//     structurally in Match, because no ordering of a flat pattern list expresses
//     excluded-ancestor state (item 19: Scope exists precisely because a flat
//     []Pattern "provably cannot express" it).
//
// # Case folding
//
// go-git's matcher is unconditionally case-sensitive (item 19, gap 1). On a
// case-insensitive host, core.ignorecase=true means pattern and candidate are folded
// identically before comparison, and the folded form must be the same one securepath
// and the snapshot keys use (the single-folded-form invariant, filesystem.md §1).
// Fold is therefore injected: this package must not guess the host's fold. nil means
// case-sensitive.
//
// # Fuzz invariants (asserted in ignore_fuzz_test.go)
//
//   - total: Match returns a bool for any input and never panics;
//   - deterministic: equal inputs give equal verdicts;
//   - precedence sound: a deeper file's verdict beats a shallower one, and the last
//     matching line in a file beats earlier lines;
//   - ancestor sound: a path under an ignored directory is always ignored;
//   - fold sound: with Fold set, two paths differing only in case agree.

// IgnoreMatcher decides whether a walk may report (and descend into) a path. rel is
// the canonical forward-slash mount-relative path with no leading slash; isDir says
// whether the path is a directory.
type IgnoreMatcher interface {
	Match(rel string, isDir bool) bool
}

// IgnoreLoader supplies the lines of the ignore file belonging to one directory.
// dir is "" for the mount root. A missing file must return (nil, nil): a directory
// without an ignore file is normal, not an error.
//
// Implementations must read through the Gate -- Ops.IgnoreLines is the one this
// package ships and the only supported way to source lines from a mount.
type IgnoreLoader interface {
	IgnoreLines(dir string) ([]string, error)
}

// LoaderMatcher is an IgnoreMatcher that absorbs one directory's ignore file as a
// walk descends. A walker calls LoadDir once per directory, outermost first, which is
// what makes "deepest file wins" well defined.
type LoaderMatcher interface {
	IgnoreMatcher
	LoadDir(dir string) error
}

// IgnoreOptions configures a TreeMatcher.
type IgnoreOptions struct {
	// Fold canonicalises one path component on case-insensitive hosts. nil means
	// case-sensitive, correct for Linux mounts.
	Fold func(string) string
	// Loader supplies per-directory ignore files. nil means AddFile only.
	Loader IgnoreLoader
	// FileName overrides the ignore file name. Default ".gitignore".
	FileName string
}

// TreeMatcher is the in-package IgnoreMatcher: parsed ignore files keyed by the
// directory they belong to.
//
// It is safe for concurrent reads once the populating walk has finished. LoadDir
// mutates, so one goroutine populates per matcher; grep.go's walk is single-threaded
// because parallel descent would make "deepest wins" depend on completion order.
type TreeMatcher struct {
	fold   func(string) string
	file   string
	loader IgnoreLoader
	// files maps a directory ("" = root) to its parsed lines in file order.
	files map[string][]ignorePattern
	// loaded records absorbed directories, so a repeated LoadDir cannot duplicate
	// patterns and change precedence.
	loaded map[string]bool
}

// ignorePattern is one parsed line.
type ignorePattern struct {
	// segs are the folded pattern components. "**" appears as its own element; a
	// non-anchored pattern is stored as {"**", <seg>}.
	segs []string
	// negate is the '!' prefix: this line re-includes.
	negate bool
	// dirOnly is the trailing '/': matches directories only.
	dirOnly bool
	// raw is the original line, kept for diagnostics.
	raw string
}

// NewTreeMatcher builds an empty matcher.
func NewTreeMatcher(opts IgnoreOptions) *TreeMatcher {
	name := opts.FileName
	if name == "" {
		name = ignoreFileName
	}
	return &TreeMatcher{
		fold:   opts.Fold,
		file:   name,
		loader: opts.Loader,
		files:  make(map[string][]ignorePattern),
		loaded: make(map[string]bool),
	}
}

// FileName is the ignore file this matcher looks for.
func (m *TreeMatcher) FileName() string { return m.file }

// AddFile parses lines as the ignore file of dir. Repeated calls for one dir append,
// preserving line order so the last line still wins.
//
// There is no error return by design: every line is either a legal pattern or
// ignored, exactly as git treats a malformed bracket expression by matching it
// literally rather than failing the walk.
func (m *TreeMatcher) AddFile(dir string, lines []string) {
	dir = strings.Trim(dir, "/")
	parsed := make([]ignorePattern, 0, len(lines))
	for _, ln := range lines {
		if p, ok := m.parseLine(ln); ok {
			parsed = append(parsed, p)
		}
	}
	if len(parsed) > 0 {
		m.files[dir] = append(m.files[dir], parsed...)
	}
}

// LoadDir reads and parses the ignore file of dir through the configured Loader,
// once. A nil Loader or a missing file is a no-op.
func (m *TreeMatcher) LoadDir(dir string) error {
	dir = strings.Trim(dir, "/")
	if m.loader == nil || m.loaded[dir] {
		return nil
	}
	m.loaded[dir] = true
	lines, err := m.loader.IgnoreLines(dir)
	if err != nil {
		return err
	}
	if lines != nil {
		m.AddFile(dir, lines)
	}
	return nil
}

// LoadedDirs reports the absorbed directories in walk order, for tests.
func (m *TreeMatcher) LoadedDirs() []string {
	out := make([]string, 0, len(m.loaded))
	for _, d := range m.sortedDirs() {
		if m.loaded[d] {
			out = append(out, d)
		}
	}
	return out
}

// Match implements IgnoreMatcher: ancestor exclusion first, then the verdict for the
// path itself.
func (m *TreeMatcher) Match(rel string, isDir bool) bool {
	rel = strings.Trim(rel, "/")
	if rel == "" {
		return false
	}
	comps := pathComponents(rel)
	// Rule 6: any excluded ancestor excludes the path, and no '!' below the excluded
	// directory brings it back. Checking ancestors first makes that structural rather
	// than dependent on pattern order.
	for i := 1; i < len(comps); i++ {
		if v, ok := m.verdict(strings.Join(comps[:i], "/"), true); ok && v {
			return true
		}
	}
	if v, ok := m.verdict(rel, isDir); ok {
		return v
	}
	return false
}

// verdict returns the verdict for exactly rel (ancestors aside) and whether any line
// matched.
//
// Iteration order encodes rule 5: directories shallow-to-deep, lines in file order, so
// the final assignment is (deepest file, latest matching line).
func (m *TreeMatcher) verdict(rel string, isDir bool) (ignored, matched bool) {
	comps := pathComponents(rel)
	for _, dir := range m.sortedDirs() {
		pats := m.files[dir]
		if len(pats) == 0 {
			continue
		}
		from, ok := m.relativeTo(dir, comps)
		if !ok {
			continue
		}
		ignored, matched = applyPatterns(pats, from, isDir, m.fold, ignored, matched)
	}
	return ignored, matched
}

// relativeTo returns rel's components below dir, and false when rel is not strictly
// below dir: a pattern from directory d never applies to d itself.
func (m *TreeMatcher) relativeTo(dir string, comps []string) ([]string, bool) {
	if dir == "" {
		return comps, true
	}
	dc := pathComponents(dir)
	if len(dc) >= len(comps) || !componentsEqualFold(dc, comps[:len(dc)], m.fold) {
		return nil, false
	}
	return comps[len(dc):], true
}

// applyPatterns folds one directory's lines into the running verdict.
func applyPatterns(pats []ignorePattern, from []string, isDir bool, fold func(string) string,
	ignored, matched bool) (bool, bool) {
	for _, p := range pats {
		if p.dirOnly && !isDir {
			continue
		}
		if !matchSegments(p.segs, from, fold) {
			continue
		}
		ignored, matched = !p.negate, true
	}
	return ignored, matched
}

// sortedDirs returns every directory with a parsed file, shallowest first then
// lexicographic. The order is explicit so a verdict never depends on map iteration
// order: that determinism is one of the fuzz invariants.
func (m *TreeMatcher) sortedDirs() []string {
	out := make([]string, 0, len(m.files))
	for d := range m.files {
		out = append(out, d)
	}
	// Insertion sort: the set is one entry per directory that has a file.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && dirLess(out[j], out[j-1]); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// dirLess orders directories shallow-first, then lexicographically, so "deepest
// wins" is a monotone walk.
func dirLess(a, b string) bool {
	ad, bd := componentCount(a), componentCount(b)
	if ad != bd {
		return ad < bd
	}
	return a < b
}

// componentCount is 0 for the root directory and 1-based otherwise.
func componentCount(dir string) int {
	if dir == "" {
		return 0
	}
	return strings.Count(dir, "/") + 1
}

// componentsEqualFold compares two component lists under the host fold.
func componentsEqualFold(a, b []string, fold func(string) string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if foldComp(fold, a[i]) != foldComp(fold, b[i]) {
			return false
		}
	}
	return true
}

// foldComp applies the host fold when one is configured.
func foldComp(fold func(string) string, s string) string {
	if fold == nil {
		return s
	}
	return fold(s)
}

// NopMatcher ignores nothing. It makes the ignore axis explicit instead of a nil
// check at every call site.
type NopMatcher struct{}

// Match always reports false.
func (NopMatcher) Match(string, bool) bool { return false }
