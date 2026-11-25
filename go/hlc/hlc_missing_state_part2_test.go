package hlc

func _raaf22830eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raaf22830eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raaf22830eReturn {
		panic(value)
	}
}
func _raaf22830eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raaf22830eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raaf22830eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raaf22830eLoop)
	if !_raaf22830eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raaf22830eLoopMatches(signal _raaf22830eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raaf22830eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raaf22830eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
