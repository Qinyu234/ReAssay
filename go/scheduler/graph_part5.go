package scheduler

func _ra158bab61RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra158bab61Return {
		panic(value)
	}
}
func _ra158bab61RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra158bab61RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra158bab61RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra158bab61Loop)
	if !_ra158bab61LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra158bab61LoopMatches(signal _ra158bab61Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra158bab61All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra158bab61Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
