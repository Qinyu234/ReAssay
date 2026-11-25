package world

func _ra4067e956RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4067e956RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4067e956RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4067e956Loop)
	if !_ra4067e956LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4067e956LoopMatches(signal _ra4067e956Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4067e956All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4067e956Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
