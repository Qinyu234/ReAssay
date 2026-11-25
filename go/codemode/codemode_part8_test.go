package codemode

func _ra7630a84aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7630a84aLoop)
	if !_ra7630a84aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7630a84aLoopMatches(signal _ra7630a84aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7630a84aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7630a84aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
