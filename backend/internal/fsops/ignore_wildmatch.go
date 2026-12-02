package fsops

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

func matchSegment(pat, name string) bool {
	return segMatch(pat, name, 0, 0)
}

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

func matchBracket(pat string, start int, name string, ni int) (matched bool, next, consumed int) {
	end, ok := bracketEnd(pat, start)
	if !ok {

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
