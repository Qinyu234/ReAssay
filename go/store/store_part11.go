package store

func (__ractx *_raf193205fCtx) _raf193205fStep6() {
	__ractx.v11, __ractx.v12 = __ractx.v0.nextID()
}
func (__ractx *_raf193205fCtx) _raf193205fCond8() bool {
	return __ractx.v12 != nil
}
func (__ractx *_raf193205fCtx) _raf193205fThen9() {
	{
		__ractx.t6, __ractx.t7 = nil, __ractx.v12
		panic(_raf193205fReturn)
	}
}
func (__ractx *_raf193205fCtx) _raf193205fIf7() {
	if __ractx._raf193205fCond8() {
		__ractx._raf193205fThen9()
	}
}
func (__ractx *_raf193205fCtx) _raf193205fStep10() {
	__ractx.v13, __ractx.v12 = __ractx.v0.tryInsertSession(tryInsertSessionArgs{project: __ractx.v8,
		cwd: __ractx.v1, provider: __ractx.v2, model: __ractx.v3,
		id: __ractx.v11, now: __ractx.v9, meta: __ractx.v4, prepare: __ractx.v5})
}
func (__ractx *_raf193205fCtx) _raf193205fCond12() bool {
	return __ractx.v12 == nil
}
func (__ractx *_raf193205fCtx) _raf193205fThen13() {
	{
		__ractx.t6, __ractx.t7 = __ractx.v13, nil
		panic(_raf193205fReturn)
	}
}
func (__ractx *_raf193205fCtx) _raf193205fIf11() {
	if __ractx._raf193205fCond12() {
		__ractx._raf193205fThen13()
	}
}
func (__ractx *_raf193205fCtx) _raf193205fCond15() bool {
	return __ractx.v10 == 0 && isUnique(__ractx.v12)
}
func (__ractx *_raf193205fCtx) _raf193205fThen16() {
	panic(_raf193205fLoop{id: 1, breakLoop: false})
}
func (__ractx *_raf193205fCtx) _raf193205fIf14() {
	if __ractx._raf193205fCond15() {
		__ractx._raf193205fThen16()
	}
}
func (__ractx *_raf193205fCtx) _raf193205fLoop5() {
	__ractx._raf193205fStep6()
	__ractx._raf193205fIf7()
	__ractx._raf193205fStep10()
	__ractx._raf193205fIf11()
	__ractx._raf193205fIf14()
	{
		__ractx.t6, __ractx.t7 = nil, __ractx.v12
		panic(_raf193205fReturn)
	}
}
func (__ractx *_raf193205fCtx) _raf193205fPost17() {
	__ractx.v10++
}
func (__ractx *_raf193205fCtx) _raf193205fFor3() {
	__ractx._raf193205fInit4()
	for {
		if _raf193205fRunLoop(1, func() {
			__ractx._raf193205fLoop5()
		}) {
			return
		}
		__ractx._raf193205fPost17()
	}
}
func (__ractx *_raf193205fCtx) execute() {
	__ractx._raf193205fStep1()
	__ractx._raf193205fStep2()
	__ractx._raf193205fFor3()
}

var _raf193205fReturn = &struct{}{}

type _raf193205fLoop struct {
	id        int
	breakLoop bool
}

func _raf193205fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
