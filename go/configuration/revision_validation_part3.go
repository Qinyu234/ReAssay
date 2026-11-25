package configuration

func _rac9f64d01RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac9f64d01RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac9f64d01Return {
		panic(value)
	}
}
func _rac9f64d01RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac9f64d01RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac9f64d01RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac9f64d01Loop)
	if !_rac9f64d01LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac9f64d01LoopMatches(signal _rac9f64d01Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac9f64d01All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac9f64d01Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
