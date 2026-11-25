package telemetry

func (__ractx *_ra344a311bCtx) _ra344a311bCase14() {
	if __ractx._ra344a311bCase8() {
		__ractx._ra344a311bCaseBody9()
		return
	} else {
		__ractx._ra344a311bCase13()
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase15() {
	if __ractx._ra344a311bCase6() {
		__ractx._ra344a311bCaseBody7()
		return
	} else {
		__ractx._ra344a311bCase14()
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase16() {
	if __ractx._ra344a311bCase4() {
		__ractx._ra344a311bCaseBody5()
		return
	} else {
		__ractx._ra344a311bCase15()
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase17() {
	if __ractx._ra344a311bCase2() {
		__ractx._ra344a311bCaseBody3()
		return
	} else {
		__ractx._ra344a311bCase16()
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bSwitch1() {
	__ractx.t3 = __ractx.v0
	__ractx._ra344a311bCase17()
}
func (__ractx *_ra344a311bCtx) execute() {
	__ractx._ra344a311bSwitch1()
}

var _ra344a311bReturn = &struct{}{}

type _ra344a311bLoop struct {
	id        int
	breakLoop bool
}

func _ra344a311bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra344a311bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra344a311bReturn {
		panic(value)
	}
}
func _ra344a311bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra344a311bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra344a311bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra344a311bLoop)
	if !_ra344a311bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra344a311bLoopMatches(signal _ra344a311bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra344a311bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra344a311bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
