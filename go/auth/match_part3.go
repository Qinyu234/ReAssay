package auth

func _ra385a340aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
			result = matchSegment(pattern[patternIndex], segments[segmentIndex]) && match(patternIndex+1, segmentIndex+1)
		}
		memo[key] = result
		return result
	}
	return match(0, 0)
}
