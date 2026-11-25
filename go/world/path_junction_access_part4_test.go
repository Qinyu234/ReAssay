package world

func _rae08637b1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae08637b1Loop)
	if !_rae08637b1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae08637b1LoopMatches(signal _rae08637b1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae08637b1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae08637b1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
