package bash

func _ra7371aca5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7371aca5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7371aca5Return {
		panic(value)
	}
}
func _ra7371aca5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7371aca5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7371aca5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7371aca5Loop)
	if !_ra7371aca5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7371aca5LoopMatches(signal _ra7371aca5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7371aca5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7371aca5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
