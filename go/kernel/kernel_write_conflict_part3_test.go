package kernel

func _racc6bee5dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racc6bee5dReturn {
		panic(value)
	}
}
func _racc6bee5dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racc6bee5dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racc6bee5dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racc6bee5dLoop)
	if !_racc6bee5dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racc6bee5dLoopMatches(signal _racc6bee5dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racc6bee5dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racc6bee5dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
