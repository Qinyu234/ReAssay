package modelserver

func (__ractx *_raaefd69cCtx) _raaefd69cStep18() {
	__ractx.v11.ID = __ractx.v2.ID
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep19() {
	__ractx.v11.Configuration = __ractx.v2.binding
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep20() {
	__ractx.v11.ContextDigest = __ractx.v2.ContextDigest
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep21() {
	__ractx.v14 = __ractx.v0.usageLine(__ractx.v2, __ractx.v11.Model, __ractx.v11.Ms)
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep22() {
	applyUsage(&__ractx.v14, __ractx.v11)
}
func (__ractx *_raaefd69cCtx) _raaefd69cCond24() bool {
	return __ractx.v15 != nil
}
func (__ractx *_raaefd69cCtx) _raaefd69cIfInit25() {
	__ractx.v15 = __ractx.v0.usage.append(__ractx.v14)
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep27() {
	__ractx.v11.Warning = __ractx.v15.Error()
}
func (__ractx *_raaefd69cCtx) _raaefd69cThen26() {
	__ractx._raaefd69cStep27()
}
func (__ractx *_raaefd69cCtx) _raaefd69cIf23() {
	__ractx._raaefd69cIfInit25()
	if __ractx._raaefd69cCond24() {
		__ractx._raaefd69cThen26()
	}
}
func (__ractx *_raaefd69cCtx) execute() {
	__ractx._raaefd69cStep1()
	__ractx._raaefd69cIf2()
	{
		deferFn := __ractx.v7
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raaefd69cStep5()
	__ractx._raaefd69cIf6()
	__ractx._raaefd69cStep10()
	__ractx._raaefd69cStep11()
	__ractx._raaefd69cIf12()
	__ractx._raaefd69cStep18()
	__ractx._raaefd69cStep19()
	__ractx._raaefd69cStep20()
	__ractx._raaefd69cStep21()
	__ractx._raaefd69cStep22()
	__ractx._raaefd69cIf23()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = __ractx.v11, __ractx.v12, nil
		panic(_raaefd69cReturn)
	}
}

var _raaefd69cReturn = &struct{}{}

type _raaefd69cLoop struct {
	id        int
	breakLoop bool
}

func _raaefd69cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raaefd69cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raaefd69cReturn {
		panic(value)
	}
}
func _raaefd69cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raaefd69cRecoverLoop(id, recover())
	}()
	fn()
	return
}
