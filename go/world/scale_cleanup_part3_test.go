package world

func _rab182c135RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab182c135Loop)
	if !_rab182c135LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab182c135LoopMatches(signal _rab182c135Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab182c135All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab182c135Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
