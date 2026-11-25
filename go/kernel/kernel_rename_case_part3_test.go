package kernel

func _raa88aa1deRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa88aa1deRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa88aa1deReturn {
		panic(value)
	}
}
func _raa88aa1deRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa88aa1deRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa88aa1deRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa88aa1deLoop)
	if !_raa88aa1deLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa88aa1deLoopMatches(signal _raa88aa1deLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa88aa1deAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa88aa1deAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
