package bash

func _raa210684cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa210684cReturn {
		panic(value)
	}
}
func _raa210684cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa210684cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa210684cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa210684cLoop)
	if !_raa210684cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa210684cLoopMatches(signal _raa210684cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa210684cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa210684cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
