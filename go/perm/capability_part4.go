package perm

func _ra3108d118RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3108d118Return {
		panic(value)
	}
}
func _ra3108d118RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3108d118RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3108d118RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3108d118Loop)
	if !_ra3108d118LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3108d118LoopMatches(signal _ra3108d118Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3108d118All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3108d118Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
