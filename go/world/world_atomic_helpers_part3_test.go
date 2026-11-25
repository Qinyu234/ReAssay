package world

func _ra35d646acLoopMatches(signal _ra35d646acLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra35d646acAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra35d646acAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
