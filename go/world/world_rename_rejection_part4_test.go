package world

func _raf68e88caRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf68e88caReturn {
		panic(value)
	}
}
func _raf68e88caRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf68e88caRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf68e88caRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf68e88caLoop)
	if !_raf68e88caLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf68e88caLoopMatches(signal _raf68e88caLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf68e88caAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf68e88caAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
