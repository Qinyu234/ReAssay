package world

func _ra82790c6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra82790c6Loop)
	if !_ra82790c6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra82790c6LoopMatches(signal _ra82790c6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra82790c6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra82790c6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
