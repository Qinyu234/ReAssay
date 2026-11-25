package world

func _ra1f23daccRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1f23daccReturn {
		panic(value)
	}
}
func _ra1f23daccRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1f23daccRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1f23daccRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1f23daccLoop)
	if !_ra1f23daccLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1f23daccLoopMatches(signal _ra1f23daccLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1f23daccAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1f23daccAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
