package perm

func _ra7a24114bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7a24114bReturn {
		panic(value)
	}
}
func _ra7a24114bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7a24114bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7a24114bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7a24114bLoop)
	if !_ra7a24114bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7a24114bLoopMatches(signal _ra7a24114bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7a24114bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7a24114bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
