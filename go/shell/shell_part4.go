package shell

func _raa7c01d5aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa7c01d5aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa7c01d5aReturn {
		panic(value)
	}
}
func _raa7c01d5aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa7c01d5aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa7c01d5aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa7c01d5aLoop)
	if !_raa7c01d5aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa7c01d5aLoopMatches(signal _raa7c01d5aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa7c01d5aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa7c01d5aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
