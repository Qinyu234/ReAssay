package world

func _rad926ecafRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad926ecafRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad926ecafRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad926ecafLoop)
	if !_rad926ecafLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad926ecafLoopMatches(signal _rad926ecafLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad926ecafAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad926ecafAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
