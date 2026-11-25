package bash

func _racc8758ceRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racc8758ceLoop)
	if !_racc8758ceLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racc8758ceLoopMatches(signal _racc8758ceLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racc8758ceAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racc8758ceAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
