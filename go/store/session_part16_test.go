package store

type _ra815604c1Loop struct {
	id        int
	breakLoop bool
}

func _ra815604c1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra815604c1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra815604c1Return {
		panic(value)
	}
}
func _ra815604c1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra815604c1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra815604c1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra815604c1Loop)
	if !_ra815604c1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra815604c1LoopMatches(signal _ra815604c1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra815604c1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra815604c1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
