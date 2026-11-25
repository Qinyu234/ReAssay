package cases

func _raf7075cd0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf7075cd0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf7075cd0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf7075cd0Loop)
	if !_raf7075cd0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf7075cd0LoopMatches(signal _raf7075cd0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf7075cd0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf7075cd0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
