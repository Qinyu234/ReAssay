package world

var _ra86f63e1bReturn = &struct{}{}

type _ra86f63e1bLoop struct {
	id        int
	breakLoop bool
}

func _ra86f63e1bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra86f63e1bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra86f63e1bReturn {
		panic(value)
	}
}
func _ra86f63e1bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra86f63e1bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra86f63e1bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra86f63e1bLoop)
	if !_ra86f63e1bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra86f63e1bLoopMatches(signal _ra86f63e1bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra86f63e1bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra86f63e1bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
