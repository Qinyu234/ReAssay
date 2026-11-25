package scheduler

import (
	"fmt"
	"unicode/utf8"
)

func graph(tasks []Task) ([]int, [][]int) {
	dependencies := make([]int, len(tasks))
	dependents := make([][]int, len(tasks))
	for after := 0; after < len(tasks); after++ {
		for before := 0; before < after; before++ {
			if conflicts(tasks[before], tasks[after]) {
				dependencies[after]++
				dependents[before] = append(dependents[before], after)
			}
		}
	}
	return dependencies, dependents
}

func conflicts(before, after Task) bool {
	return overlap(before.WritePaths, after.ReadPaths) ||
		overlap(before.WritePaths, after.WritePaths) ||
		overlap(before.ReadPaths, after.WritePaths)
}

func overlap(left, right []string) bool {
	for _, a := range left {
		for _, b := range right {
			if a == "*" || b == "*" || a == b {
				return true
			}
		}
	}
	return false
}

func CapOutput(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + fmt.Sprintf("\n[output truncated: %d of %d bytes]", cut, len(s))
}
