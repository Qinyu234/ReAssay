package cases

func _ra3315f158RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3315f158Return {
		panic(value)
	}
}
func _ra3315f158RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3315f158RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3315f158RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3315f158Loop)
	if !_ra3315f158LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3315f158LoopMatches(signal _ra3315f158Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3315f158All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3315f158Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
