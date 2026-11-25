package world

import "strings"

func looksLikeShortName(part string) (result1 bool) {
	__ractx := &_raa52d07cbCtx{v0: part}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa52d07cbRecoverReturn(value)
	}()
	defer func() {
		_raa52d07cbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa52d07cbCtx struct {
	v0     string
	t1     bool
	v2     int
	v3     string
	v4     int
	defers []func()
}

func (__ractx *_raa52d07cbCtx) _raa52d07cbStep1() {
	__ractx.v2 = strings.LastIndexByte(__ractx.v0, '~')
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbCond3() bool {
	return __ractx.v2 < 0
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbThen4() {
	{
		__ractx.t1 = false
		panic(_raa52d07cbReturn)
	}
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbIf2() {
	if __ractx._raa52d07cbCond3() {
		__ractx._raa52d07cbThen4()
	}
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbStep5() {
	__ractx.v3 = __ractx.v0[__ractx.v2+1:]
	__ractx.v4 = 0
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbCond7() bool {
	return _raAll(func() bool {
		return __ractx.v4 < len(__ractx.v3)
	}, func() bool {
		return __ractx.v3[__ractx.v4] >= '0'
	}, func() bool {
		return __ractx.v3[__ractx.v4] <= '9'
	})
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbStep9() {
	__ractx.v4++
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbLoop8() {
	__ractx._raa52d07cbStep9()
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbFor6() {
	for __ractx._raa52d07cbCond7() {
		if _raa52d07cbRunLoop(1, func() {
			__ractx._raa52d07cbLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbCond11() bool {
	return __ractx.v4 == 0
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbThen12() {
	{
		__ractx.t1 = false
		panic(_raa52d07cbReturn)
	}
}
func (__ractx *_raa52d07cbCtx) _raa52d07cbIf10() {
	if __ractx._raa52d07cbCond11() {
		__ractx._raa52d07cbThen12()
	}
}
func (__ractx *_raa52d07cbCtx) execute() {
	__ractx._raa52d07cbStep1()
	__ractx._raa52d07cbIf2()
	__ractx._raa52d07cbStep5()
	__ractx._raa52d07cbFor6()
	__ractx._raa52d07cbIf10()
	{
		__ractx.t1 = __ractx.v4 == len(__ractx.v3) || __ractx.v3[__ractx.v4] == '.'
		panic(_raa52d07cbReturn)
	}
}

var _raa52d07cbReturn = &struct{}{}
