package world

var _rae64cb89bReturn = &struct{}{}

type _rae64cb89bLoop struct {
	id        int
	breakLoop bool
}

func _rae64cb89bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae64cb89bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae64cb89bReturn {
		panic(value)
	}
}
func _rae64cb89bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae64cb89bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae64cb89bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae64cb89bLoop)
	if !_rae64cb89bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae64cb89bLoopMatches(signal _rae64cb89bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae64cb89bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae64cb89bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
