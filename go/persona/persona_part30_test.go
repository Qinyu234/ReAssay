package persona

func _ra7cdb6079RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7cdb6079RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7cdb6079RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7cdb6079Loop)
	if !_ra7cdb6079LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7cdb6079LoopMatches(signal _ra7cdb6079Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7cdb6079All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7cdb6079Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
