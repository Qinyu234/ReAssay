package kernel

func _rab144687eLoopMatches(signal _rab144687eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab144687eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab144687eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
