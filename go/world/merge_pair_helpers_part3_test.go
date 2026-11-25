package world

func _ra40ddfd99RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra40ddfd99Return {
		panic(value)
	}
}
func _ra40ddfd99RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra40ddfd99RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra40ddfd99RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra40ddfd99Loop)
	if !_ra40ddfd99LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra40ddfd99LoopMatches(signal _ra40ddfd99Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra40ddfd99All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra40ddfd99Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
