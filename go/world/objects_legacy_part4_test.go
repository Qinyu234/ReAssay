package world

func _ra7e690e04RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7e690e04RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7e690e04RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7e690e04Loop)
	if !_ra7e690e04LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7e690e04LoopMatches(signal _ra7e690e04Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7e690e04All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7e690e04Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
