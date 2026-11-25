package llm

func _raa17adabLoopMatches(signal _raa17adabLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa17adabAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa17adabAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
