package fsops

// This file is the wildmatch engine: rule 4 of ignore.go. It ports the matching
// behaviour of git's wildmatch.c as described in research item 19 (go-git is a port
// of wildmatch.c at tag v2.54.0), confined to the subset an ignore pattern can spell.
//
// Two deliberate behaviours, both matching wildmatch.c:
//
//   - a malformed bracket expression ("[abc" with no closing ']') is a literal '[',
//     not an error: git does not fail a walk over a broken ignore line;
//   - a ']' in the first body position is a literal, per POSIX, and a leading '!' or
//     '^' negates the set.

// matchSegments matches folded pattern components against folded path components.
//
// '**' is the only multi-component element. The recursion consumes at least one
// element of one slice per frame, so depth is bounded by len(pat)+len(path) and the
// whole match is polynomial: a pattern like "**/**/**" cannot blow up.
func matchSegments(pat, path []string, fold func(string) string) bool {
	if len(pat) == 0 {
		return len(path) == 0
	}
	if pat[0] == "**" {
		return matchDoubleStar(pat, path, fold)
	}
	if len(path) == 0 {
		return false
	}
	if !matchSegment(pat[0], foldComp(fold, path[0])) {
		return false
	}
	return matchSegments(pat[1:], path[1:], fold)
}

// matchDoubleStar handles a leading '**'.
//
// A trailing "/**" matches everything *inside*, not the directory itself, which is why the
// len(pat)==1 case requires at least one path component. That distinction is what makes
// "a/**" ignore "a/b" without also ignoring "a", so a negation inside "a" remains meaningful
// for "a" itself.
func matchDoubleStar(pat, path []string, fold func(string) string) bool {
	if len(pat) == 1 {
		return len(path) > 0
	}
	for i := 0; i <= len(path); i++ {
		if matchSegments(pat[1:], path[i:], fold) {
			return true
		}
	}
	return false
}

// matchSegment is wildmatch without WM_PATHNAME, confined to one component: '*' and
// '?' never cross a separator, '[...]' is a bracket expression, and '\x' is a literal
// x.
func matchSegment(pat, name string) bool {
	return segMatch(pat, name, 0, 0)
}

// segMatch advances through pat and name together.
func segMatch(pat, name string, pi, ni int) bool {
	for pi < len(pat) {
		switch pat[pi] {
		case '*':
			return matchStar(pat, name, pi, ni)
		case '?':
			if ni >= len(name) {
				return false
			}
			pi++
			ni++
		case '\\':
			pi, ni = pi+1, ni+1
			if pi >= len(pat) {
				// A trailing backslash matches a literal backslash.
				return ni == len(name)
			}
			if ni > len(name) || name[ni-1] != pat[pi] {
				return false
			}
			pi++
		case '[':
			ok, next, consumed := matchBracket(pat, pi, name, ni)
			if !ok {
				return false
			}
			pi, ni = next, ni+consumed
		default:
			if ni >= len(name) || name[ni] != pat[pi] {
				return false
			}
			pi++
			ni++
		}
	}
	return ni == len(name)
}

// matchStar handles a '*' run. Consecutive stars collapse to one, so a '**' inside a
// component behaves like '*', per wildmatch without WM_PATHNAME.
func matchStar(pat, name string, pi, ni int) bool {
	for pi < len(pat) && pat[pi] == '*' {
		pi++
	}
	if pi == len(pat) {
		return true
	}
	for i := ni; i <= len(name); i++ {
		if segMatch(pat, name, pi, i) {
			return true
		}
	}
	return false
}

// matchBracket evaluates the bracket expression at pat[start] == '['. It returns
// whether it matched name[ni], the index past the expression, and how many bytes were
// consumed (0 or 1).
func matchBracket(pat string, start int, name string, ni int) (matched bool, next, consumed int) {
	end, ok := bracketEnd(pat, start)
	if !ok {
		// Unterminated: '[' is a literal byte.
		if ni >= len(name) {
			return false, start + 1, 0
		}
		return name[ni] == '[', start + 1, 1
	}
	if ni >= len(name) {
		return false, end + 1, 0
	}
	c := name[ni]
	body := pat[start+1 : end]
	neg := false
	if len(body) > 0 && (body[0] == '!' || body[0] == '^') {
		neg = true
		body = body[1:]
	}
	hit := bracketContains(body, c)
	if neg {
		hit = !hit
	}
	return hit, end + 1, 1
}

// bracketContains reports whether the bracket body matches byte c, honouring ranges
// ("a-z") and backslash escapes.
func bracketContains(body string, c byte) bool {
	for i := 0; i < len(body); {
		if i+2 < len(body) && body[i+1] == '-' {
			if body[i] <= c && c <= body[i+2] {
				return true
			}
			i += 3
			continue
		}
		if body[i] == '\\' && i+1 < len(body) {
			if body[i+1] == c {
				return true
			}
			i += 2
			continue
		}
		if body[i] == c {
			return true
		}
		i++
	}
	return false
}

// bracketEnd finds the ']' closing the expression opened at pat[start] == '['. A ']'
// in the first body position is literal (POSIX rule); a leading '!' or '^' does not
// change that.
func bracketEnd(pat string, start int) (int, bool) {
	i := start + 1
	if i < len(pat) && (pat[i] == '!' || pat[i] == '^') {
		i++
	}
	if i < len(pat) && pat[i] == ']' {
		i++
	}
	for i < len(pat) {
		if pat[i] == '\\' && i+1 < len(pat) {
			i += 2
			continue
		}
		if pat[i] == ']' {
			return i, true
		}
		i++
	}
	return 0, false
}
