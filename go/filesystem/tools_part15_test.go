package filesystem

func _rac3ababcbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac3ababcbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac3ababcbReturn {
		panic(value)
	}
}
func _rac3ababcbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac3ababcbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac3ababcbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac3ababcbLoop)
	if !_rac3ababcbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac3ababcbLoopMatches(signal _rac3ababcbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac3ababcbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac3ababcbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
