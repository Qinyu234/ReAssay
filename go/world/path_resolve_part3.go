package world

func _rab308d8dLoopMatches(signal _rab308d8dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab308d8dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab308d8dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
