package world

func _ra3b3c780bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3b3c780bLoop)
	if !_ra3b3c780bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3b3c780bLoopMatches(signal _ra3b3c780bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3b3c780bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3b3c780bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
