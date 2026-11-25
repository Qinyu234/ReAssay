package shell

func _ra6c597d43RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6c597d43Loop)
	if !_ra6c597d43LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6c597d43LoopMatches(signal _ra6c597d43Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6c597d43All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6c597d43Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
