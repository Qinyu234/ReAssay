package world

func _ra6d0ec60RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6d0ec60RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6d0ec60Return {
		panic(value)
	}
}
func _ra6d0ec60RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6d0ec60RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6d0ec60RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6d0ec60Loop)
	if !_ra6d0ec60LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6d0ec60LoopMatches(signal _ra6d0ec60Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6d0ec60All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6d0ec60Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
