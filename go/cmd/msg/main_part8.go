package main

func _ra141cbdebRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra141cbdebReturn {
		panic(value)
	}
}
func _ra141cbdebRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra141cbdebRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra141cbdebRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra141cbdebLoop)
	if !_ra141cbdebLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra141cbdebLoopMatches(signal _ra141cbdebLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra141cbdebAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra141cbdebAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
