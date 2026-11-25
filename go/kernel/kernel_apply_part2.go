package kernel

func (__ractx *_ra4756916bCtx) _ra4756916bIf11() {
	__ractx._ra4756916bIfInit13()
	if __ractx._ra4756916bCond12() {
		__ractx._ra4756916bThen14()
	}
}
func (__ractx *_ra4756916bCtx) _ra4756916bStep15() {
	__ractx.v8, __ractx.v9 = __ractx.v0.applyOpsLocked(__ractx.v2)
}
func (__ractx *_ra4756916bCtx) _ra4756916bCond17() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra4756916bCtx) _ra4756916bThen18() {
	{
		__ractx.t3, __ractx.t4 = Receipt{}, __ractx.v9
		panic(_ra4756916bReturn)
	}
}
func (__ractx *_ra4756916bCtx) _ra4756916bIf16() {
	if __ractx._ra4756916bCond17() {
		__ractx._ra4756916bThen18()
	}
}
func (__ractx *_ra4756916bCtx) execute() {
	__ractx._ra4756916bStep1()
	__ractx._ra4756916bIf2()
	__ractx._ra4756916bStep6()
	__ractx._ra4756916bIf7()
	__ractx._ra4756916bIf11()
	__ractx._ra4756916bStep15()
	__ractx._ra4756916bIf16()
	{
		__ractx.t3, __ractx.t4 = __ractx.v0.commitAppliedLocked(__ractx.v1, __ractx.v5, __ractx.v6, __ractx.v8)
		panic(_ra4756916bReturn)
	}
}

var _ra4756916bReturn = &struct{}{}

type _ra4756916bLoop struct {
	id        int
	breakLoop bool
}

func _ra4756916bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4756916bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4756916bReturn {
		panic(value)
	}
}
func _ra4756916bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4756916bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4756916bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4756916bLoop)
	if !_ra4756916bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4756916bLoopMatches(signal _ra4756916bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4756916bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4756916bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
