package modelserver

func (__ractx *_ra96908a7cCtx) _ra96908a7cIf2() {
	__ractx._ra96908a7cIfInit4()
	if __ractx._ra96908a7cCond3() {
		__ractx._ra96908a7cThen5()
	}
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cCond7() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cIfInit8() {
	__ractx.v9 = __ractx.v0.bindEndpoint(&__ractx.v7)
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cThen9() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = ChatRequest{}, "", __ractx.v9
		panic(_ra96908a7cReturn)
	}
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cIf6() {
	__ractx._ra96908a7cIfInit8()
	if __ractx._ra96908a7cCond7() {
		__ractx._ra96908a7cThen9()
	}
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cStep10() {
	__ractx.v10, __ractx.v11 = __ractx.v0.sessionContext(__ractx.v2, __ractx.v7)
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cCond12() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cThen13() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = ChatRequest{}, "", __ractx.v11
		panic(_ra96908a7cReturn)
	}
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cIf11() {
	if __ractx._ra96908a7cCond12() {
		__ractx._ra96908a7cThen13()
	}
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cStep14() {
	__ractx.v7.ContextDigest = __ractx.v10
}
func (__ractx *_ra96908a7cCtx) execute() {
	__ractx._ra96908a7cStep1()
	__ractx._ra96908a7cIf2()
	__ractx._ra96908a7cIf6()
	__ractx._ra96908a7cStep10()
	__ractx._ra96908a7cIf11()
	__ractx._ra96908a7cStep14()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = __ractx.v7, __ractx.v10, nil
		panic(_ra96908a7cReturn)
	}
}

var _ra96908a7cReturn = &struct{}{}

type _ra96908a7cLoop struct {
	id        int
	breakLoop bool
}

func _ra96908a7cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra96908a7cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra96908a7cReturn {
		panic(value)
	}
}
func _ra96908a7cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra96908a7cRecoverLoop(id, recover())
	}()
	fn()
	return
}
