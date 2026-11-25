package filesystem

func (__ractx *_ra988f4bbfCtx) _ra988f4bbfCond16() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep18() {
	__ractx.v0.Fatalf("open chain: %v", __ractx.v6)
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfThen17() {
	__ractx._ra988f4bbfStep18()
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfIf15() {
	if __ractx._ra988f4bbfCond16() {
		__ractx._ra988f4bbfThen17()
	}
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep19() {
	__ractx.v11, __ractx.v6 = New(__ractx.v5, __ractx.v10, testMount())
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfCond21() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep23() {
	__ractx.v0.Fatalf("new manager: %v", __ractx.v6)
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfThen22() {
	__ractx._ra988f4bbfStep23()
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfIf20() {
	if __ractx._ra988f4bbfCond21() {
		__ractx._ra988f4bbfThen22()
	}
}
func (__ractx *_ra988f4bbfCtx) execute() {
	__ractx._ra988f4bbfStep1()
	__ractx._ra988f4bbfIf2()
	__ractx._ra988f4bbfRange6()
	__ractx._ra988f4bbfStep14()
	__ractx._ra988f4bbfIf15()
	__ractx._ra988f4bbfStep19()
	__ractx._ra988f4bbfIf20()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v11, __ractx.v5, __ractx.v10
		panic(_ra988f4bbfReturn)
	}
}

var _ra988f4bbfReturn = &struct{}{}

type _ra988f4bbfLoop struct {
	id        int
	breakLoop bool
}

func _ra988f4bbfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra988f4bbfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra988f4bbfReturn {
		panic(value)
	}
}
func _ra988f4bbfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra988f4bbfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra988f4bbfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra988f4bbfLoop)
	if !_ra988f4bbfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra988f4bbfLoopMatches(signal _ra988f4bbfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
