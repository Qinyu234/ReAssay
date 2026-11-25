package world

func _rad78c5dd7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad78c5dd7Loop)
	if !_rad78c5dd7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad78c5dd7LoopMatches(signal _rad78c5dd7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad78c5dd7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad78c5dd7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
