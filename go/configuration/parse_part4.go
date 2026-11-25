package configuration

func _rad6270603RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad6270603Loop)
	if !_rad6270603LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad6270603LoopMatches(signal _rad6270603Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad6270603All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad6270603Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
