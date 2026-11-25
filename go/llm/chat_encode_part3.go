package llm

func _ra7e198a3fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7e198a3fLoop)
	if !_ra7e198a3fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7e198a3fLoopMatches(signal _ra7e198a3fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7e198a3fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7e198a3fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
