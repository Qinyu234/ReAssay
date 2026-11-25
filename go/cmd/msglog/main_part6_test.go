package main

func _ra3090b27eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3090b27eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3090b27eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3090b27eLoop)
	if !_ra3090b27eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3090b27eLoopMatches(signal _ra3090b27eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3090b27eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3090b27eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
