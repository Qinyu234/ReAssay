package world

func _ra815826b6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra815826b6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra815826b6Return {
		panic(value)
	}
}
func _ra815826b6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra815826b6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra815826b6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra815826b6Loop)
	if !_ra815826b6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra815826b6LoopMatches(signal _ra815826b6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra815826b6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra815826b6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
