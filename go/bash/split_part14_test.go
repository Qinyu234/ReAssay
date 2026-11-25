package bash

func _rada4f655aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rada4f655aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rada4f655aReturn {
		panic(value)
	}
}
func _rada4f655aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rada4f655aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rada4f655aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rada4f655aLoop)
	if !_rada4f655aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rada4f655aLoopMatches(signal _rada4f655aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rada4f655aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rada4f655aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
