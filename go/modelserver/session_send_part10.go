package modelserver

func (__ractx *_ra8cb80cddCtx) _ra8cb80cddStep9() {
	__ractx.v0.flights.finish(receiptKey(__ractx.v2, __ractx.v3.ID), __ractx.v5, nil, __ractx.v11)
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddThen8() {
	__ractx._ra8cb80cddStep9()
	{
		__ractx.t6, __ractx.t7 = nil, __ractx.v11
		panic(_ra8cb80cddReturn)
	}
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddIf6() {
	if __ractx._ra8cb80cddCond7() {
		__ractx._ra8cb80cddThen8()
	}
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddStep10() {
	__ractx.v0.publish(__ractx.v3, __ractx.v4, __ractx.v9, __ractx.v10, __ractx.v5)
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddCond12() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddIfInit13() {
	__ractx.v12 = appendAssistantOnce(__ractx.v0.sessions, __ractx.v2, __ractx.v3.ID, *__ractx.v9)
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddThen14() {
	{
		__ractx.t6, __ractx.t7 = nil, storeError(__ractx.v12)
		panic(_ra8cb80cddReturn)
	}
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddIf11() {
	__ractx._ra8cb80cddIfInit13()
	if __ractx._ra8cb80cddCond12() {
		__ractx._ra8cb80cddThen14()
	}
}
func (__ractx *_ra8cb80cddCtx) execute() {
	__ractx._ra8cb80cddIf1()
	__ractx._ra8cb80cddStep5()
	__ractx._ra8cb80cddIf6()
	__ractx._ra8cb80cddStep10()
	__ractx._ra8cb80cddIf11()
	{
		__ractx.t6, __ractx.t7 = __ractx.v9, nil
		panic(_ra8cb80cddReturn)
	}
}

var _ra8cb80cddReturn = &struct{}{}

type _ra8cb80cddLoop struct {
	id        int
	breakLoop bool
}

func _ra8cb80cddRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8cb80cddRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8cb80cddReturn {
		panic(value)
	}
}
func _ra8cb80cddRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8cb80cddRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8cb80cddRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8cb80cddLoop)
	if !_ra8cb80cddLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8cb80cddLoopMatches(signal _ra8cb80cddLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
