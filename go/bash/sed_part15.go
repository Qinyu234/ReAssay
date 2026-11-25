package bash

func _ra8f52b657LoopMatches(signal _ra8f52b657Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8f52b657All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8f52b657Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
