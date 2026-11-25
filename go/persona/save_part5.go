package persona

func _ra75d5f01RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra75d5f01Loop)
	if !_ra75d5f01LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra75d5f01LoopMatches(signal _ra75d5f01Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra75d5f01All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra75d5f01Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
