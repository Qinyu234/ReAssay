package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Gitignore matching, reduced to what a file runtime needs: comments, negation,
// directory-only patterns, anchored patterns, `*`, `?` and `**`.
//
// The subset is deliberate. A full gitignore engine would need its own tests and
// its own bug surface; what is here is the part projects actually write, and the
// README says which part that is. A pattern outside the subset is not silently
// ignored: it matches literally, so a wrong assumption shows up as "the file is
// still there" rather than as a mystery.
type ignoreRule struct {
	base     string // directory holding the .gitignore, "" for the root
	pattern  string
	negate   bool
	dirOnly  bool
	anchored bool
}

func parseIgnore(base, text string) []ignoreRule {
	var rules []ignoreRule
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rule := ignoreRule{base: base}
		if strings.HasPrefix(line, "!") {
			rule.negate = true
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			rule.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if strings.HasPrefix(line, "/") {
			rule.anchored = true
			line = strings.TrimPrefix(line, "/")
		} else if strings.Contains(line, "/") {
			// A pattern with a slash in the middle is anchored at the directory
			// holding the file, which is what git does.
			rule.anchored = true
		}
		rule.pattern = line
		if rule.pattern == "" {
			continue
		}
		rules = append(rules, rule)
	}
	return rules
}

// readIgnore loads <dir>/.gitignore; a missing file is an empty rule set, not an
// error, because most directories have none.
func readIgnore(dir, base string) []ignoreRule {
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		return nil
	}
	return parseIgnore(base, string(data))
}

func (r ignoreRule) match(rel string, isDir bool) bool {
	if r.base != "" {
		if !strings.HasPrefix(rel, r.base+"/") {
			return false
		}
		rel = rel[len(r.base)+1:]
	}
	if r.dirOnly && !isDir {
		return false
	}
	if r.anchored {
		return matchGlob(r.pattern, rel)
	}
	// Unanchored: the pattern names a component anywhere in the path.
	for _, segment := range strings.Split(rel, "/") {
		if matchSegment(r.pattern, segment) {
			return true
		}
	}
	return false
}

// ignored reports whether a path is excluded. The last matching rule wins, which
// is how negation works.
func ignored(rules []ignoreRule, rel string, isDir bool) bool {
	verdict := false
	for _, rule := range rules {
		if rule.match(rel, isDir) {
			verdict = !rule.negate
		}
	}
	return verdict
}

// ignoredTree is ignored, plus every ancestor directory of the path: a file
// inside an ignored directory is ignored even when the rule names the directory.
func ignoredTree(rules []ignoreRule, rel string) bool {
	if ignored(rules, rel, false) {
		return true
	}
	for i := strings.LastIndexByte(rel, '/'); i > 0; i = strings.LastIndexByte(rel[:i], '/') {
		if ignored(rules, rel[:i], true) {
			return true
		}
	}
	return false
}

func matchGlob(pattern, name string) bool {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegments(pattern, segments []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			if len(pattern) == 1 {
				return true
			}
			for i := 0; i <= len(segments); i++ {
				if matchSegments(pattern[1:], segments[i:]) {
					return true
				}
			}
			return false
		}
		if len(segments) == 0 {
			return false
		}
		if !matchSegment(pattern[0], segments[0]) {
			return false
		}
		pattern, segments = pattern[1:], segments[1:]
	}
	return len(segments) == 0
}

// matchSegment is `*` and `?` within one path component.
func matchSegment(pattern, name string) bool {
	if pattern == "" {
		return name == ""
	}
	switch pattern[0] {
	case '*':
		for i := 0; i <= len(name); i++ {
			if matchSegment(pattern[1:], name[i:]) {
				return true
			}
		}
		return false
	case '?':
		if name == "" {
			return false
		}
		return matchSegment(pattern[1:], name[1:])
	default:
		if name == "" || name[0] != pattern[0] {
			return false
		}
		return matchSegment(pattern[1:], name[1:])
	}
}
