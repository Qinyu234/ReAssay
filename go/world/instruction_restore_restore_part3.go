package world

func _ra4c833a96RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4c833a96Loop)
	if !_ra4c833a96LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4c833a96LoopMatches(signal _ra4c833a96Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4c833a96All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4c833a96Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
