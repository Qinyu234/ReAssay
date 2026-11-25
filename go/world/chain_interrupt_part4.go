package world

func _ra150543aeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra150543aeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra150543aeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra150543aeLoop)
	if !_ra150543aeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra150543aeLoopMatches(signal _ra150543aeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra150543aeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra150543aeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
