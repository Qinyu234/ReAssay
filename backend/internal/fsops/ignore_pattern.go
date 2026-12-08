package fsops

import "strings"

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

func stripNegation(s string) (string, bool) {
	if s != "" && s[0] == '!' {
		return s[1:], true
	}
	return s, false
}

func stripEscapedPrefix(s string) string {
	if len(s) >= 2 && s[0] == '\\' && (s[1] == '#' || s[1] == '!') {
		return s[1:]
	}
	return s
}

func stripDirSuffix(s string) (string, bool) {
	if !strings.HasSuffix(s, "/") || strings.HasSuffix(s, `\/`) {
		return s, false
	}
	return strings.TrimRight(s, "/"), true
}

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
