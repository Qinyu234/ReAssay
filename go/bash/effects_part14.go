package bash

import (
	"fmt"
	"strings"
)

func _ra2c61a3e6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2c61a3e6Loop)
	if !_ra2c61a3e6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2c61a3e6LoopMatches(signal _ra2c61a3e6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2c61a3e6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2c61a3e6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func summarizeDocker(state resourceState) string {
	return fmt.Sprintf("images=%d containers=%d", countLines(state.images), countLines(state.containers))
}
func countLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}
func hasWord(args []string, word string) bool {
	for _, arg := range args {
		if arg == word {
			return true
		}
	}
	return false
}
