package world

func _ra21a79e7eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra21a79e7eReturn {
		panic(value)
	}
}
func _ra21a79e7eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra21a79e7eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra21a79e7eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra21a79e7eLoop)
	if !_ra21a79e7eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra21a79e7eLoopMatches(signal _ra21a79e7eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra21a79e7eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra21a79e7eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
