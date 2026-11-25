package agent

func _ra939c515cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra939c515cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra939c515cReturn {
		panic(value)
	}
}
func _ra939c515cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra939c515cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra939c515cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra939c515cLoop)
	if !_ra939c515cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra939c515cLoopMatches(signal _ra939c515cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra939c515cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra939c515cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
