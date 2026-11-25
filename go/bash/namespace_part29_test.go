package bash

func _rab151cb7aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab151cb7aLoop)
	if !_rab151cb7aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab151cb7aLoopMatches(signal _rab151cb7aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab151cb7aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab151cb7aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
