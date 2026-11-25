package configuration

func _ra2ee7fa02RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2ee7fa02RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2ee7fa02Return {
		panic(value)
	}
}
func _ra2ee7fa02RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2ee7fa02RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2ee7fa02RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2ee7fa02Loop)
	if !_ra2ee7fa02LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2ee7fa02LoopMatches(signal _ra2ee7fa02Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2ee7fa02All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2ee7fa02Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
