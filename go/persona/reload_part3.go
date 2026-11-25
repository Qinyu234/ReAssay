package persona

func _ra9d238b95RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9d238b95Loop)
	if !_ra9d238b95LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9d238b95LoopMatches(signal _ra9d238b95Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9d238b95All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9d238b95Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
