package bash

func _ra7fb2ac4eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7fb2ac4eLoop)
	if !_ra7fb2ac4eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7fb2ac4eLoopMatches(signal _ra7fb2ac4eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7fb2ac4eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7fb2ac4eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func atomEnters(atom Atom, target *scope) bool {
	for _, scope := range atom.enters {
		if scope == target {
			return true
		}
	}
	return false
}
