package world

func _ra5f9d8d34RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5f9d8d34Return {
		panic(value)
	}
}
func _ra5f9d8d34RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5f9d8d34RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5f9d8d34RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5f9d8d34Loop)
	if !_ra5f9d8d34LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5f9d8d34LoopMatches(signal _ra5f9d8d34Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5f9d8d34All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5f9d8d34Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
