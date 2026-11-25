package auth

func patternCovers(parent, child []string) bool {
	type state struct{ parentIndex, childIndex int }
	memo := make(map[state]bool)
	var covers func(parentIndex, childIndex int) bool
	covers = func(parentIndex, childIndex int) bool {
		key := state{parentIndex, childIndex}
		if cached, ok := memo[key]; ok {
			return cached
		}
		var result bool
		switch {
		case parentIndex == len(parent):
			result = childIndex == len(child)
		case parent[parentIndex] == "**":
			for next := childIndex + 1; next <= len(child); next++ {
				if covers(parentIndex+1, next) {
					result = true
					break
				}
			}
		case childIndex < len(child) && child[childIndex] != "**":
			if matchSegment(parent[parentIndex], child[childIndex]) {
				result = covers(parentIndex+1, childIndex+1)
			}
		}
		memo[key] = result
		return result
	}
	return covers(0, 0)
}
