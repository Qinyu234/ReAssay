package fsops

import "strings"

// This file parses one .gitignore line into an ignorePattern (rules 1-3 of ignore.go).
//
// The canonical form is not text here -- unlike fs_sed, an ignore file is authored by
// humans and by other tools, so it is accepted as written and never re-emitted. That
// is why parsing is total (no error return): an unparseable line is not a diagnostic,
// it simply matches nothing, which is git's behaviour.

// parseLine parses one line. It returns false for a line that contributes no pattern:
// blank, comment, or a lone '!'/trailing-slash remainder.
//
// The trailing-space rule is the one Go reimplementations get wrong (item 19 names
// sabhiram/go-gitignore's strings.Trim bug): spaces are dropped only when unescaped,
// so `foo\ ` keeps its trailing space and `foo   ` does not.
func (m *TreeMatcher) parseLine(line string) (ignorePattern, bool) {
	p := ignorePattern{raw: line}
	s := trimTrailingUnescapedSpaces(line)
	if s == "" || s[0] == '#' {
		return ignorePattern{}, false
	}
	s, p.negate = stripNegation(s)
	if s == "" {
		return ignorePattern{}, false
	}
	s = stripEscapedPrefix(s)
	// A leading '/' anchors the pattern to the ignore file's directory and is not part of
	// the first component. It must be recorded before the empty first segment is dropped,
	// or "/b.txt" would be indistinguishable from the unanchored "b.txt".
	anchored := strings.HasPrefix(s, "/")
	s = strings.TrimPrefix(s, "/")
	s, p.dirOnly = stripDirSuffix(s)
	if s == "" {
		return ignorePattern{}, false
	}
	segs := splitPatternSegments(s)
	if len(segs) == 0 {
		return ignorePattern{}, false
	}
	// Rule 3: a slash anywhere but the trailing position anchors the pattern to the
	// ignore file's directory; otherwise it matches a basename at any depth, i.e.
	// "**/<pat>".
	if len(segs) > 1 {
		anchored = true
	}
	if !anchored {
		segs = []string{"**", segs[0]}
	}
	p.segs = make([]string, len(segs))
	for i, seg := range segs {
		p.segs[i] = foldComp(m.fold, seg)
	}
	return p, true
}

// stripNegation removes a leading '!', reporting whether one was present.
func stripNegation(s string) (string, bool) {
	if s != "" && s[0] == '!' {
		return s[1:], true
	}
	return s, false
}

// stripEscapedPrefix removes the backslash that escapes a leading '#' or '!', so the
// escaped byte is not re-read as syntax.
func stripEscapedPrefix(s string) string {
	if len(s) >= 2 && s[0] == '\\' && (s[1] == '#' || s[1] == '!') {
		return s[1:]
	}
	return s
}

// stripDirSuffix removes a trailing '/' and reports dirOnly. A trailing "\/" is an
// escaped slash and stays part of the name.
func stripDirSuffix(s string) (string, bool) {
	if !strings.HasSuffix(s, "/") || strings.HasSuffix(s, `\/`) {
		return s, false
	}
	return strings.TrimRight(s, "/"), true
}

// trimTrailingUnescapedSpaces drops trailing spaces that are not backslash escaped.
func trimTrailingUnescapedSpaces(s string) string {
	end := len(s)
	for end > 0 && s[end-1] == ' ' {
		bs := 0
		for i := end - 2; i >= 0 && s[i] == '\\'; i-- {
			bs++
		}
		if bs%2 == 1 {
			break
		}
		end--
	}
	return s[:end]
}

// splitPatternSegments splits on unescaped '/'. Escapes are preserved verbatim inside
// a segment so matchSegment can interpret them.
func splitPatternSegments(s string) []string {
	out := make([]string, 0, 4)
	var cur strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			cur.WriteByte(c)
			cur.WriteByte(s[i+1])
			i++
			continue
		}
		if c == '/' {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}
