package world

func _ra7b8d24ceRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7b8d24ceLoop)
	if !_ra7b8d24ceLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7b8d24ceLoopMatches(signal _ra7b8d24ceLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7b8d24ceAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7b8d24ceAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
