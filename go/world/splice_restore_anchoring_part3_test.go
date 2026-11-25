package world

func _racfad897RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racfad897RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racfad897Return {
		panic(value)
	}
}
func _racfad897RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racfad897RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racfad897RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racfad897Loop)
	if !_racfad897LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racfad897LoopMatches(signal _racfad897Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racfad897All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racfad897Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
