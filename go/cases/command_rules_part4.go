package cases

func _ra6abfc1a5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6abfc1a5Loop)
	if !_ra6abfc1a5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6abfc1a5LoopMatches(signal _ra6abfc1a5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6abfc1a5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6abfc1a5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
