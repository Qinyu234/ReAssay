package world

var _ra53cc5f3dReturn = &struct{}{}

type _ra53cc5f3dLoop struct {
	id        int
	breakLoop bool
}

func _ra53cc5f3dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra53cc5f3dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra53cc5f3dReturn {
		panic(value)
	}
}
func _ra53cc5f3dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra53cc5f3dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra53cc5f3dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra53cc5f3dLoop)
	if !_ra53cc5f3dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra53cc5f3dLoopMatches(signal _ra53cc5f3dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra53cc5f3dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra53cc5f3dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
