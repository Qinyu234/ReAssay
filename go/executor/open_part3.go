package executor

func _ra81cb43feRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra81cb43feRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra81cb43feReturn {
		panic(value)
	}
}
func _ra81cb43feRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra81cb43feRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra81cb43feRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra81cb43feLoop)
	if !_ra81cb43feLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra81cb43feLoopMatches(signal _ra81cb43feLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra81cb43feAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra81cb43feAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
