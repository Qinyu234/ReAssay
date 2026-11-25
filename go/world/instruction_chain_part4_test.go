package world

func _rae49e0503RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae49e0503RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae49e0503RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae49e0503Loop)
	if !_rae49e0503LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae49e0503LoopMatches(signal _rae49e0503Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae49e0503All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae49e0503Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
