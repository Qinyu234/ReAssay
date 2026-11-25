package world

type _rab3fc3f44Loop struct {
	id        int
	breakLoop bool
}

func _rab3fc3f44RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab3fc3f44RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab3fc3f44Return {
		panic(value)
	}
}
func _rab3fc3f44RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab3fc3f44RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab3fc3f44RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab3fc3f44Loop)
	if !_rab3fc3f44LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab3fc3f44LoopMatches(signal _rab3fc3f44Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab3fc3f44All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab3fc3f44Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
