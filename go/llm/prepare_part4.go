package llm

func _raa38b95f2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa38b95f2Return {
		panic(value)
	}
}
func _raa38b95f2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa38b95f2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa38b95f2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa38b95f2Loop)
	if !_raa38b95f2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa38b95f2LoopMatches(signal _raa38b95f2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa38b95f2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa38b95f2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
