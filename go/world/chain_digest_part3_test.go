package world

func _ra1a2ab21eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1a2ab21eReturn {
		panic(value)
	}
}
func _ra1a2ab21eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1a2ab21eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1a2ab21eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1a2ab21eLoop)
	if !_ra1a2ab21eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1a2ab21eLoopMatches(signal _ra1a2ab21eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1a2ab21eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1a2ab21eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
