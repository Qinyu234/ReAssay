package filesystem

func _ra89381950RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra89381950Loop)
	if !_ra89381950LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra89381950LoopMatches(signal _ra89381950Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra89381950All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra89381950Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
