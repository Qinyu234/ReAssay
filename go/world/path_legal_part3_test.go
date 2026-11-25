package world

func _ra4de2023bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4de2023bLoop)
	if !_ra4de2023bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4de2023bLoopMatches(signal _ra4de2023bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4de2023bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4de2023bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
