package world

func _ra3866b402LoopMatches(signal _ra3866b402Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3866b402All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3866b402Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
