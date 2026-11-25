package cases

func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fFor1() {
	__ractx._ra8e2c5a4fInit2()
	for __ractx._ra8e2c5a4fCond3() {
		if _ra8e2c5a4fRunLoop(1, func() {
			__ractx._ra8e2c5a4fLoop4()
		}) {
			return
		}
		__ractx._ra8e2c5a4fPost12()
	}
}
func (__ractx *_ra8e2c5a4fCtx) execute() {
	__ractx._ra8e2c5a4fFor1()
	{
		__ractx.t1 = false
		panic(_ra8e2c5a4fReturn)
	}
}

var _ra8e2c5a4fReturn = &struct{}{}

type _ra8e2c5a4fLoop struct {
	id        int
	breakLoop bool
}

func _ra8e2c5a4fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8e2c5a4fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8e2c5a4fReturn {
		panic(value)
	}
}
func _ra8e2c5a4fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8e2c5a4fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8e2c5a4fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8e2c5a4fLoop)
	if !_ra8e2c5a4fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8e2c5a4fLoopMatches(signal _ra8e2c5a4fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8e2c5a4fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8e2c5a4fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
