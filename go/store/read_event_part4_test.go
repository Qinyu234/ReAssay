package store

func _rab816ebf0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab816ebf0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab816ebf0Return {
		panic(value)
	}
}
func _rab816ebf0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab816ebf0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab816ebf0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab816ebf0Loop)
	if !_rab816ebf0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab816ebf0LoopMatches(signal _rab816ebf0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab816ebf0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab816ebf0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
