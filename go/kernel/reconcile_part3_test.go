package kernel

func _raecef5c2aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raecef5c2aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raecef5c2aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raecef5c2aLoop)
	if !_raecef5c2aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raecef5c2aLoopMatches(signal _raecef5c2aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raecef5c2aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raecef5c2aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
