package telemetry

func _raf164bdf7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf164bdf7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf164bdf7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf164bdf7Loop)
	if !_raf164bdf7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf164bdf7LoopMatches(signal _raf164bdf7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf164bdf7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf164bdf7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
