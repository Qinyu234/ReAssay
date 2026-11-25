package world

func _ra706d6826RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra706d6826Loop)
	if !_ra706d6826LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra706d6826LoopMatches(signal _ra706d6826Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra706d6826All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra706d6826Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
