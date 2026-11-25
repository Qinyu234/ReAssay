package world

var _raf56e114Return = &struct{}{}

type _raf56e114Loop struct {
	id        int
	breakLoop bool
}

func _raf56e114RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf56e114RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf56e114Return {
		panic(value)
	}
}
func _raf56e114RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf56e114RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf56e114RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf56e114Loop)
	if !_raf56e114LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf56e114LoopMatches(signal _raf56e114Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf56e114All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf56e114Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
