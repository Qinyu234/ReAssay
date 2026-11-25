package world

func _radf8ec899RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radf8ec899RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radf8ec899Return {
		panic(value)
	}
}
func _radf8ec899RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radf8ec899RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radf8ec899RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radf8ec899Loop)
	if !_radf8ec899LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radf8ec899LoopMatches(signal _radf8ec899Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radf8ec899All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radf8ec899Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
