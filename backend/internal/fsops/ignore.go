package fsops

import "strings"

type IgnoreMatcher interface {
	Match(rel string, isDir bool) bool
}

type IgnoreLoader interface {
	IgnoreLines(dir string) ([]string, error)
}

type LoaderMatcher interface {
	IgnoreMatcher
	LoadDir(dir string) error
}

type IgnoreOptions struct {
	Fold func(string) string

	Loader IgnoreLoader

	FileName string
}

type TreeMatcher struct {
	fold   func(string) string
	file   string
	loader IgnoreLoader

	files map[string][]ignorePattern

	loaded map[string]bool
}

type ignorePattern struct {
	segs []string

	negate bool

	dirOnly bool

	raw string
}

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

func (m *TreeMatcher) FileName() string { return m.file }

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

func (m *TreeMatcher) LoadedDirs() []string {
	out := make([]string, 0, len(m.loaded))
	for _, d := range m.sortedDirs() {
		if m.loaded[d] {
			out = append(out, d)
		}
	}
	return out
}

func (m *TreeMatcher) Match(rel string, isDir bool) bool {
	rel = strings.Trim(rel, "/")
	if rel == "" {
		return false
	}
	rawComps := pathComponents(rel)
	comps := make([]string, 0, len(rawComps))
	for _, c := range rawComps {
		if c != "" {
			comps = append(comps, c)
		}
	}
	if len(comps) == 0 {
		return false
	}
	normRel := strings.Join(comps, "/")

	for i := 1; i < len(comps); i++ {
		if v, ok := m.verdict(strings.Join(comps[:i], "/"), true); ok && v {
			return true
		}
	}
	if v, ok := m.verdict(normRel, isDir); ok {
		return v
	}
	return false
}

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

func (m *TreeMatcher) sortedDirs() []string {
	out := make([]string, 0, len(m.files))
	for d := range m.files {
		out = append(out, d)
	}

	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && dirLess(out[j], out[j-1]); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func dirLess(a, b string) bool {
	ad, bd := componentCount(a), componentCount(b)
	if ad != bd {
		return ad < bd
	}
	return a < b
}

func componentCount(dir string) int {
	if dir == "" {
		return 0
	}
	return strings.Count(dir, "/") + 1
}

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

func foldComp(fold func(string) string, s string) string {
	if fold == nil {
		return s
	}
	return fold(s)
}

type NopMatcher struct{}

func (NopMatcher) Match(string, bool) bool { return false }
