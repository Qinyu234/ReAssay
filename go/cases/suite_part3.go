package cases

func _rad570d438RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad570d438RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad570d438Return {
		panic(value)
	}
}
func _rad570d438RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad570d438RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad570d438RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad570d438Loop)
	if !_rad570d438LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad570d438LoopMatches(signal _rad570d438Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad570d438All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad570d438Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
