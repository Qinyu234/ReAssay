package world

type _ra53b588cdLoop struct {
	id        int
	breakLoop bool
}

func _ra53b588cdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra53b588cdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra53b588cdReturn {
		panic(value)
	}
}
func _ra53b588cdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra53b588cdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra53b588cdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra53b588cdLoop)
	if !_ra53b588cdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra53b588cdLoopMatches(signal _ra53b588cdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra53b588cdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra53b588cdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
