package world

func _raf09c6dcaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf09c6dcaReturn {
		panic(value)
	}
}
func _raf09c6dcaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf09c6dcaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf09c6dcaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf09c6dcaLoop)
	if !_raf09c6dcaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf09c6dcaLoopMatches(signal _raf09c6dcaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf09c6dcaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf09c6dcaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
