package cases

func _ra4d407d85RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4d407d85Loop)
	if !_ra4d407d85LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4d407d85LoopMatches(signal _ra4d407d85Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4d407d85All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4d407d85Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
