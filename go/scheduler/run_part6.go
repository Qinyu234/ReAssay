package scheduler

func _ra10fcced5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra10fcced5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra10fcced5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra10fcced5Loop)
	if !_ra10fcced5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra10fcced5LoopMatches(signal _ra10fcced5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra10fcced5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra10fcced5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
