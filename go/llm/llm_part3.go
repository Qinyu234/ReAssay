package llm

func (__ractx *_raa17adabCtx) _raa17adabIf2() {
	if __ractx._raa17adabCond3() {
		__ractx._raa17adabThen4()
	}
}
func (__ractx *_raa17adabCtx) _raa17adabStep5() {
	__ractx.v8, __ractx.v7 = exchange(__ractx.v6, httpClient(__ractx.v1), __ractx.v2.Provider)
}
func (__ractx *_raa17adabCtx) _raa17adabCond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raa17adabCtx) _raa17adabThen8() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v7
		panic(_raa17adabReturn)
	}
}
func (__ractx *_raa17adabCtx) _raa17adabIf6() {
	if __ractx._raa17adabCond7() {
		__ractx._raa17adabThen8()
	}
}
func (__ractx *_raa17adabCtx) _raa17adabStep9() {
	__ractx.v9, __ractx.v7 = decode(__ractx.v5.Wire, __ractx.v8)
}
func (__ractx *_raa17adabCtx) _raa17adabCond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raa17adabCtx) _raa17adabThen12() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v7
		panic(_raa17adabReturn)
	}
}
func (__ractx *_raa17adabCtx) _raa17adabIf10() {
	if __ractx._raa17adabCond11() {
		__ractx._raa17adabThen12()
	}
}
func (__ractx *_raa17adabCtx) _raa17adabStep13() {
	__ractx.v9.Raw = __ractx.v8
}
func (__ractx *_raa17adabCtx) execute() {
	__ractx._raa17adabStep1()
	__ractx._raa17adabIf2()
	__ractx._raa17adabStep5()
	__ractx._raa17adabIf6()
	__ractx._raa17adabStep9()
	__ractx._raa17adabIf10()
	__ractx._raa17adabStep13()
	{
		__ractx.t3, __ractx.t4 = __ractx.v9, nil
		panic(_raa17adabReturn)
	}
}

var _raa17adabReturn = &struct{}{}

type _raa17adabLoop struct {
	id        int
	breakLoop bool
}

func _raa17adabRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa17adabRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa17adabReturn {
		panic(value)
	}
}
func _raa17adabRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa17adabRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa17adabRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa17adabLoop)
	if !_raa17adabLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
