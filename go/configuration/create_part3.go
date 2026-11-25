package configuration

func _ra55f34c0eLoopMatches(signal _ra55f34c0eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra55f34c0eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra55f34c0eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
