package filesystem

func _rad5541946RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad5541946Loop)
	if !_rad5541946LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad5541946LoopMatches(signal _rad5541946Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad5541946All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad5541946Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
