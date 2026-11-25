package world

func _ra5df41ef8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5df41ef8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5df41ef8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5df41ef8Loop)
	if !_ra5df41ef8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5df41ef8LoopMatches(signal _ra5df41ef8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5df41ef8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5df41ef8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
