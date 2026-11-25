package world

type _raadd23c61Loop struct {
	id        int
	breakLoop bool
}

func _raadd23c61RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raadd23c61RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raadd23c61Return {
		panic(value)
	}
}
func _raadd23c61RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raadd23c61RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raadd23c61RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raadd23c61Loop)
	if !_raadd23c61LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raadd23c61LoopMatches(signal _raadd23c61Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raadd23c61All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raadd23c61Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
