package auth

func matchSegment(pattern, segment string) bool {
	pat := []rune(pattern)
	seg := []rune(segment)
	patternIndex, segmentIndex := 0, 0
	star := -1
	starMatch := 0
	for segmentIndex < len(seg) {
		if patternIndex < len(pat) && pat[patternIndex] == '*' {
			star = patternIndex
			starMatch = segmentIndex
			patternIndex++
			continue
		}
		if patternIndex < len(pat) && pat[patternIndex] == seg[segmentIndex] {
			patternIndex++
			segmentIndex++
			continue
		}
		if star >= 0 {
			starMatch++
			segmentIndex = starMatch
			patternIndex = star + 1
			continue
		}
		return false
	}
	for patternIndex < len(pat) && pat[patternIndex] == '*' {
		patternIndex++
	}
	return patternIndex == len(pat)
}

func matchesPattern(segments, pattern []string) bool {
	type state struct{ patternIndex, segmentIndex int }
	memo := make(map[state]bool)
	var match func(patternIndex, segmentIndex int) bool
	match = func(patternIndex, segmentIndex int) bool {
		key := state{patternIndex, segmentIndex}
		if cached, ok := memo[key]; ok {
			return cached
		}
		var result bool
		switch {
		case patternIndex == len(pattern):
			result = segmentIndex == len(segments)
		case pattern[patternIndex] == "**":
			for next := segmentIndex + 1; next <= len(segments); next++ {
				if match(patternIndex+1, next) {
					result = true
					break
				}
			}
		case segmentIndex < len(segments):
			result = matchSegment(pattern[patternIndex], segments[segmentIndex]) &&
				match(patternIndex+1, segmentIndex+1)
		}
		memo[key] = result
		return result
	}
	return match(0, 0)
}
