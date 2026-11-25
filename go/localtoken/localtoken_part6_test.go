package localtoken_test

func _rab822aa3dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab822aa3dReturn {
		panic(value)
	}
}
func _rab822aa3dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab822aa3dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab822aa3dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab822aa3dLoop)
	if !_rab822aa3dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab822aa3dLoopMatches(signal _rab822aa3dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab822aa3dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab822aa3dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
