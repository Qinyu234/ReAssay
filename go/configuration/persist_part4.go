package configuration

func _ra441a84ecRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra441a84ecRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra441a84ecReturn {
		panic(value)
	}
}
func _ra441a84ecRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra441a84ecRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra441a84ecRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra441a84ecLoop)
	if !_ra441a84ecLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra441a84ecLoopMatches(signal _ra441a84ecLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra441a84ecAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra441a84ecAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
