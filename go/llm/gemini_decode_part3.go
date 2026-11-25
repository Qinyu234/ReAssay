package llm

func _raf7021db3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf7021db3Loop)
	if !_raf7021db3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf7021db3LoopMatches(signal _raf7021db3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf7021db3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf7021db3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
