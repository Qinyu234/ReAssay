package gate

func _ra8c719aafRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8c719aafLoop)
	if !_ra8c719aafLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8c719aafLoopMatches(signal _ra8c719aafLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8c719aafAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8c719aafAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
