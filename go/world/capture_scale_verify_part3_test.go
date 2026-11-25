package world

func _rac7e916d6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac7e916d6Loop)
	if !_rac7e916d6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac7e916d6LoopMatches(signal _rac7e916d6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac7e916d6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac7e916d6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
