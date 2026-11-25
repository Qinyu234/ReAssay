package world

func _ra5c6ebb38RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5c6ebb38RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5c6ebb38Return {
		panic(value)
	}
}
func _ra5c6ebb38RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5c6ebb38RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5c6ebb38RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5c6ebb38Loop)
	if !_ra5c6ebb38LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5c6ebb38LoopMatches(signal _ra5c6ebb38Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5c6ebb38All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5c6ebb38Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
