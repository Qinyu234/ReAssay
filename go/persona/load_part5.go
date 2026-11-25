package persona

func _rac62960dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac62960dLoop)
	if !_rac62960dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac62960dLoopMatches(signal _rac62960dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac62960dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac62960dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
