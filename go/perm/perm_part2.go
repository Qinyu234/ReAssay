package perm

var _ra5c6556ffReturn = &struct{}{}

type _ra5c6556ffLoop struct {
	id        int
	breakLoop bool
}

func _ra5c6556ffRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5c6556ffRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5c6556ffReturn {
		panic(value)
	}
}
func _ra5c6556ffRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5c6556ffRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5c6556ffRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5c6556ffLoop)
	if !_ra5c6556ffLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5c6556ffLoopMatches(signal _ra5c6556ffLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5c6556ffAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5c6556ffAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
