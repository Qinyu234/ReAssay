package world

func _ra87d46dcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra87d46dcLoop)
	if !_ra87d46dcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra87d46dcLoopMatches(signal _ra87d46dcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra87d46dcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra87d46dcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
