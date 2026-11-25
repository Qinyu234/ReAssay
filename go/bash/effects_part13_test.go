package bash

func _rac2a90b18RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac2a90b18Loop)
	if !_rac2a90b18LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac2a90b18LoopMatches(signal _rac2a90b18Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac2a90b18All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac2a90b18Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
