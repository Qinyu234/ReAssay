package world

func (__ractx *_rafe1c999eCtx) _rafe1c999eCase44() {
	if __ractx._rafe1c999eCase6() {
		__ractx._rafe1c999eCaseBody7()
		return
	} else {
		__ractx._rafe1c999eCase43()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase45() {
	if __ractx._rafe1c999eCase4() {
		__ractx._rafe1c999eCaseBody5()
		return
	} else {
		__ractx._rafe1c999eCase44()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase46() {
	if __ractx._rafe1c999eCase2() {
		__ractx._rafe1c999eCaseBody3()
		return
	} else {
		__ractx._rafe1c999eCase45()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eSwitch1() {
	__ractx.t8 = __ractx.v0.Kind
	__ractx._rafe1c999eCase46()
}
func (__ractx *_rafe1c999eCtx) execute() {
	__ractx._rafe1c999eSwitch1()
}

var _rafe1c999eReturn = &struct{}{}

type _rafe1c999eLoop struct {
	id        int
	breakLoop bool
}

func _rafe1c999eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafe1c999eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafe1c999eReturn {
		panic(value)
	}
}
func _rafe1c999eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafe1c999eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafe1c999eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafe1c999eLoop)
	if !_rafe1c999eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafe1c999eLoopMatches(signal _rafe1c999eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafe1c999eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafe1c999eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
