package world

func _ra367ede8fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra367ede8fLoop)
	if !_ra367ede8fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra367ede8fLoopMatches(signal _ra367ede8fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra367ede8fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra367ede8fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
