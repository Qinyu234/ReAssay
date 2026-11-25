package bash

func _ra68bea1dbLoopMatches(signal _ra68bea1dbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra68bea1dbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra68bea1dbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
