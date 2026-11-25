package world

func _ra18184b92RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra18184b92Loop)
	if !_ra18184b92LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra18184b92LoopMatches(signal _ra18184b92Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra18184b92All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra18184b92Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
