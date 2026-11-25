package world

func _raa0e7b0d2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa0e7b0d2Return {
		panic(value)
	}
}
func _raa0e7b0d2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa0e7b0d2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa0e7b0d2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa0e7b0d2Loop)
	if !_raa0e7b0d2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa0e7b0d2LoopMatches(signal _raa0e7b0d2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa0e7b0d2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa0e7b0d2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
