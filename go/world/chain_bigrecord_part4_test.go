package world

func _raa8d7f0bdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa8d7f0bdLoop)
	if !_raa8d7f0bdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa8d7f0bdLoopMatches(signal _raa8d7f0bdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa8d7f0bdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa8d7f0bdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
