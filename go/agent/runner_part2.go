package agent

func _rabf420a39RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabf420a39RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabf420a39Return {
		panic(value)
	}
}
func _rabf420a39RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabf420a39RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabf420a39RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabf420a39Loop)
	if !_rabf420a39LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabf420a39LoopMatches(signal _rabf420a39Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabf420a39All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabf420a39Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
