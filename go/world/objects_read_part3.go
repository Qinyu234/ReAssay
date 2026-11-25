package world

func _ra26d69d85LoopMatches(signal _ra26d69d85Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra26d69d85All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra26d69d85Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
