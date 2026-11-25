package main

func _rac4621a8eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac4621a8eLoop)
	if !_rac4621a8eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac4621a8eLoopMatches(signal _rac4621a8eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac4621a8eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac4621a8eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
