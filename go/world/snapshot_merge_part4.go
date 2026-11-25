package world

func _raa39a6129RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa39a6129Loop)
	if !_raa39a6129LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa39a6129LoopMatches(signal _raa39a6129Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa39a6129All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa39a6129Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
