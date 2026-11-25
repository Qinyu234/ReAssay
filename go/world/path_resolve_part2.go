package world

func (__ractx *_rab308d8dCtx) _rab308d8dCond17() bool {
	return __ractx.v13 != nil
}
func (__ractx *_rab308d8dCtx) _rab308d8dThen18() {
	{
		__ractx.t3, __ractx.t4 = "", __ractx.v13
		panic(_rab308d8dReturn)
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dIf16() {
	if __ractx._rab308d8dCond17() {
		__ractx._rab308d8dThen18()
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dCond20() bool {
	return __ractx.v12
}
func (__ractx *_rab308d8dCtx) _rab308d8dThen21() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v11, nil
		panic(_rab308d8dReturn)
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dIf19() {
	if __ractx._rab308d8dCond20() {
		__ractx._rab308d8dThen21()
	}
}
func (__ractx *_rab308d8dCtx) _rab308d8dStep22() {
	__ractx.v7 = __ractx.v11
}
func (__ractx *_rab308d8dCtx) _rab308d8dLoop14() {
	__ractx._rab308d8dStep15()
	__ractx._rab308d8dIf16()
	__ractx._rab308d8dIf19()
	__ractx._rab308d8dStep22()
}
func (__ractx *_rab308d8dCtx) _rab308d8dRange12() {
	__ractx._rab308d8dRangeValue13()
	for __ractx.v8, __ractx.v9 = range __ractx.t16 {
		if _rab308d8dRunLoop(2, func() {
			__ractx._rab308d8dLoop14()
		}) {
			return
		}
	}
}
func (__ractx *_rab308d8dCtx) execute() {
	__ractx._rab308d8dIf1()
	__ractx._rab308d8dStep4()
	__ractx._rab308d8dRange5()
	__ractx._rab308d8dStep11()
	__ractx._rab308d8dRange12()
	{
		__ractx.t3, __ractx.t4 = __ractx.v7, nil
		panic(_rab308d8dReturn)
	}
}

var _rab308d8dReturn = &struct{}{}

type _rab308d8dLoop struct {
	id        int
	breakLoop bool
}

func _rab308d8dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab308d8dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab308d8dReturn {
		panic(value)
	}
}
func _rab308d8dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab308d8dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab308d8dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab308d8dLoop)
	if !_rab308d8dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
