package world

func _raa0498d26RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa0498d26RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa0498d26RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa0498d26Loop)
	if !_raa0498d26LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa0498d26LoopMatches(signal _raa0498d26Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa0498d26All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa0498d26Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
