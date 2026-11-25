package store

func (__ractx *_rae9789cb0Ctx) _rae9789cb0IfInit12() {
	__ractx.v4 = applySearchUpdates(__ractx.v0, __ractx.v2)
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Then13() {
	{
		__ractx.t1 = __ractx.v4
		panic(_rae9789cb0Return)
	}
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0If10() {
	__ractx._rae9789cb0IfInit12()
	if __ractx._rae9789cb0Cond11() {
		__ractx._rae9789cb0Then13()
	}
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0Loop2() {
	__ractx._rae9789cb0Step3()
	__ractx._rae9789cb0If4()
	__ractx._rae9789cb0If7()
	__ractx._rae9789cb0If10()
}
func (__ractx *_rae9789cb0Ctx) _rae9789cb0For1() {
	for {
		if _rae9789cb0RunLoop(1, func() {
			__ractx._rae9789cb0Loop2()
		}) {
			return
		}
	}
}
func (__ractx *_rae9789cb0Ctx) execute() {
	__ractx._rae9789cb0For1()
}

var _rae9789cb0Return = &struct{}{}

type _rae9789cb0Loop struct {
	id        int
	breakLoop bool
}

func _rae9789cb0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae9789cb0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae9789cb0Return {
		panic(value)
	}
}
func _rae9789cb0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae9789cb0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae9789cb0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae9789cb0Loop)
	if !_rae9789cb0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae9789cb0LoopMatches(signal _rae9789cb0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae9789cb0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae9789cb0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
