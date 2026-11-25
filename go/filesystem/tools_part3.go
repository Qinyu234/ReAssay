package filesystem

func _ra3108017eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3108017eLoop)
	if !_ra3108017eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3108017eLoopMatches(signal _ra3108017eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3108017eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3108017eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
