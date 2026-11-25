package world

func _raa415542dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa415542dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa415542dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa415542dLoop)
	if !_raa415542dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa415542dLoopMatches(signal _raa415542dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa415542dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa415542dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
