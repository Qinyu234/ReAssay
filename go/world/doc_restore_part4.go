package world

import "unicode/utf8"

func _ra591b233RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra591b233Loop)
	if !_ra591b233LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra591b233LoopMatches(signal _ra591b233Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra591b233All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra591b233Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func containsInt(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
func utf8Valid(text string) bool {
	return utf8.ValidString(text)
}
