package world

func _ra148241e9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra148241e9Return {
		panic(value)
	}
}
func _ra148241e9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra148241e9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra148241e9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra148241e9Loop)
	if !_ra148241e9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra148241e9LoopMatches(signal _ra148241e9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra148241e9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra148241e9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
