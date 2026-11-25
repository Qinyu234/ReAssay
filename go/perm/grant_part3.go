package perm

func _ra92f18712RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra92f18712Loop)
	if !_ra92f18712LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra92f18712LoopMatches(signal _ra92f18712Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra92f18712All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra92f18712Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
