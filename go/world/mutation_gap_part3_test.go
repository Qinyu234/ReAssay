package world

func _rae8e8a8f3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae8e8a8f3Loop)
	if !_rae8e8a8f3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae8e8a8f3LoopMatches(signal _rae8e8a8f3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae8e8a8f3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae8e8a8f3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
