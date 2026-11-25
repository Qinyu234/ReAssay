package llm

func _raf7484d4bLoopMatches(signal _raf7484d4bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf7484d4bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf7484d4bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
