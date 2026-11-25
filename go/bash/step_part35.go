package bash

func _raa7c5eaeeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa7c5eaeeLoop)
	if !_raa7c5eaeeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa7c5eaeeLoopMatches(signal _raa7c5eaeeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa7c5eaeeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa7c5eaeeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
