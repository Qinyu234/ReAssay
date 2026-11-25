package world

func _raf8757be2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf8757be2Loop)
	if !_raf8757be2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf8757be2LoopMatches(signal _raf8757be2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf8757be2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf8757be2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func hasVolume(path string) bool {
	return len(path) >= 2 && path[1] == ':'
}
