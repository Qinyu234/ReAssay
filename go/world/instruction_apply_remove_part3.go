package world

func _rab4923fa8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab4923fa8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab4923fa8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab4923fa8Loop)
	if !_rab4923fa8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab4923fa8LoopMatches(signal _rab4923fa8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab4923fa8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab4923fa8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
