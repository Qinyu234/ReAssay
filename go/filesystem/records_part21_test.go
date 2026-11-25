package filesystem

func _ra8711dacfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8711dacfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8711dacfReturn {
		panic(value)
	}
}
func _ra8711dacfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8711dacfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8711dacfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8711dacfLoop)
	if !_ra8711dacfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8711dacfLoopMatches(signal _ra8711dacfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8711dacfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8711dacfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
