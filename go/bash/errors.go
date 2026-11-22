package bash

import (
	"sort"
	"strings"

	"reassay/world"
)

func HideHostRoot(err error, root string) error {
	if err == nil || root == "" || !strings.Contains(err.Error(), root) {
		return err
	}
	return hiddenPathError{err: err, root: root}
}

type hiddenPathError struct {
	err  error
	root string
}

func (e hiddenPathError) Error() string {
	text := e.err.Error()
	text = strings.ReplaceAll(text, e.root+`\`, "")
	text = strings.ReplaceAll(text, e.root+"/", "")
	text = strings.ReplaceAll(text, e.root, "")
	return strings.ReplaceAll(text, `\`, "/")
}

func (e hiddenPathError) Unwrap() error { return e.err }

func HideHostRootWorld(w *world.World, err error) error {
	if w == nil {
		return err
	}
	return HideHostRoot(err, w.Root())
}

func HideHostRootText(w *world.World, mount Mount, text string) string {
	if w == nil || text == "" || !mount.Valid() {
		return text
	}
	return replaceHostRoot(text, w.Root(), mount.Path())
}

type hostRootPattern struct {
	text    string
	escaped bool
}

func replaceHostRoot(text, root, virtual string) string {
	if root == "" || text == "" {
		return text
	}
	patterns := hostRootPatterns(root)

	var b strings.Builder
	last := 0
	for index := 0; index < len(text); {
		pattern, matched := matchHostRoot(text[index:], patterns)
		if !matched {
			index++
			continue
		}
		b.WriteString(text[last:index])
		if index > 0 && text[index-1] == '/' && strings.HasPrefix(virtual, "/") {
			b.WriteString(virtual[1:])
		} else {
			b.WriteString(virtual)
		}
		index += len(pattern.text)
		if strings.HasSuffix(pattern.text, `\`) || strings.HasSuffix(pattern.text, "/") {
			b.WriteString("/")
		}
		start := index
		for index < len(text) && isHostPathByte(text[index]) {
			index++
		}
		if index > start {
			tail := text[start:index]
			if pattern.escaped {
				tail = strings.ReplaceAll(tail, `\\`, "/")
			} else {
				tail = strings.ReplaceAll(tail, `\`, "/")
			}
			b.WriteString(tail)
		}
		last = index
	}
	if last == 0 {
		return text
	}
	b.WriteString(text[last:])
	return b.String()
}

func hostRootPatterns(root string) []hostRootPattern {
	forms := []string{root}
	if slashed := strings.ReplaceAll(root, `\`, "/"); slashed != root {
		forms = append(forms, slashed)
	}

	seen := make(map[string]bool)
	var patterns []hostRootPattern
	add := func(text string, escaped bool) {
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		patterns = append(patterns, hostRootPattern{text: text, escaped: escaped})
	}
	for _, form := range forms {
		add(form+`\`, false)
		add(form+"/", false)
		if escaped := strings.ReplaceAll(form, `\`, `\\`); escaped != form {
			add(escaped+`\\`, true)
			add(escaped, true)
		}
		add(form, false)
	}
	sort.SliceStable(patterns, func(i, j int) bool {
		return len(patterns[i].text) > len(patterns[j].text)
	})
	return patterns
}

func matchHostRoot(text string, patterns []hostRootPattern) (hostRootPattern, bool) {
	for _, pattern := range patterns {
		if hasFoldPrefix(text, pattern.text) {
			return pattern, true
		}
	}
	return hostRootPattern{}, false
}

func hasFoldPrefix(text, prefix string) bool {
	if len(text) < len(prefix) {
		return false
	}
	for index := 0; index < len(prefix); index++ {
		if lowerASCII(text[index]) != lowerASCII(prefix[index]) {
			return false
		}
	}
	return true
}

func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

func isHostPathByte(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	case c >= 0x80:
		return true
	}
	switch c {
	case '_', '-', '.', '/', '\\':
		return true
	}
	return false
}
