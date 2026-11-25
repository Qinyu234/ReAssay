package world

func _ra45b1a80dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra45b1a80dReturn {
		panic(value)
	}
}
func _ra45b1a80dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra45b1a80dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra45b1a80dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra45b1a80dLoop)
	if !_ra45b1a80dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra45b1a80dLoopMatches(signal _ra45b1a80dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra45b1a80dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra45b1a80dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
