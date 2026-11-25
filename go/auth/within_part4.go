package auth

func _ra7849ab5cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7849ab5cReturn {
		panic(value)
	}
}
func _ra7849ab5cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7849ab5cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7849ab5cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7849ab5cLoop)
	if !_ra7849ab5cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7849ab5cLoopMatches(signal _ra7849ab5cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7849ab5cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7849ab5cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
