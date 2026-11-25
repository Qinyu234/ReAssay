package world

func _rabcb33a83RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabcb33a83RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabcb33a83Return {
		panic(value)
	}
}
func _rabcb33a83RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabcb33a83RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabcb33a83RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabcb33a83Loop)
	if !_rabcb33a83LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabcb33a83LoopMatches(signal _rabcb33a83Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabcb33a83All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabcb33a83Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
