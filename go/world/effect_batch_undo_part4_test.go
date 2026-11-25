package world

func _ra4e8c64c7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4e8c64c7Return {
		panic(value)
	}
}
func _ra4e8c64c7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4e8c64c7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4e8c64c7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4e8c64c7Loop)
	if !_ra4e8c64c7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4e8c64c7LoopMatches(signal _ra4e8c64c7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4e8c64c7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4e8c64c7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
