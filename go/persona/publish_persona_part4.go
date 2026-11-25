package persona

func _raddbb36ceRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raddbb36ceReturn {
		panic(value)
	}
}
func _raddbb36ceRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raddbb36ceRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raddbb36ceRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raddbb36ceLoop)
	if !_raddbb36ceLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raddbb36ceLoopMatches(signal _raddbb36ceLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raddbb36ceAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raddbb36ceAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
