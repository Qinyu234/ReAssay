package world

func _rad6b45c5aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad6b45c5aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad6b45c5aReturn {
		panic(value)
	}
}
func _rad6b45c5aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad6b45c5aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad6b45c5aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad6b45c5aLoop)
	if !_rad6b45c5aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad6b45c5aLoopMatches(signal _rad6b45c5aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad6b45c5aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad6b45c5aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
