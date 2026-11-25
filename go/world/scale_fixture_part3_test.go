package world

func _rae5abc0beRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae5abc0beReturn {
		panic(value)
	}
}
func _rae5abc0beRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae5abc0beRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae5abc0beRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae5abc0beLoop)
	if !_rae5abc0beLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae5abc0beLoopMatches(signal _rae5abc0beLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae5abc0beAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae5abc0beAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
