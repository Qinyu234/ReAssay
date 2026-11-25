package store

func _ra2b695dd5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2b695dd5Return {
		panic(value)
	}
}
func _ra2b695dd5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2b695dd5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2b695dd5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2b695dd5Loop)
	if !_ra2b695dd5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2b695dd5LoopMatches(signal _ra2b695dd5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2b695dd5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2b695dd5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
