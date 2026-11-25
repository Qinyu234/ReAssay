package world

func _ra836a5673RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra836a5673Loop)
	if !_ra836a5673LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra836a5673LoopMatches(signal _ra836a5673Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra836a5673All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra836a5673Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
