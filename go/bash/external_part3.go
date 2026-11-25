package bash

func linksAdded(before, after []string) (result1 []string) {
	__ractx := &_ra158d593dCtx{v0: before, v1: after}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra158d593dRecoverReturn(value)
	}()
	defer func() {
		_ra158d593dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra158d593dCtx struct {
	v0     []string
	v1     []string
	t2     []string
	v3     map[string]bool
	v4     string
	v5     []string
	v6     string
	defers []func()
	t8     []string
	t9     []string
}

func (__ractx *_ra158d593dCtx) _ra158d593dStep1() {
	__ractx.v3 = make(map[string]bool, len(__ractx.v0))
}
func (__ractx *_ra158d593dCtx) _ra158d593dRangeValue3() {
	__ractx.t8 = __ractx.v0
}
func (__ractx *_ra158d593dCtx) _ra158d593dStep5() {
	__ractx.v3[__ractx.v4] = true
}
func (__ractx *_ra158d593dCtx) _ra158d593dLoop4() {
	__ractx._ra158d593dStep5()
}
func (__ractx *_ra158d593dCtx) _ra158d593dRange2() {
	__ractx._ra158d593dRangeValue3()
	for _, __ractx.v4 = range __ractx.t8 {
		if _ra158d593dRunLoop(1, func() {
			__ractx._ra158d593dLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra158d593dCtx) _ra158d593dRangeValue7() {
	__ractx.t9 = __ractx.v1
}
func (__ractx *_ra158d593dCtx) _ra158d593dCond10() bool {
	return !__ractx.v3[__ractx.v6]
}
func (__ractx *_ra158d593dCtx) _ra158d593dStep12() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6)
}
func (__ractx *_ra158d593dCtx) _ra158d593dThen11() {
	__ractx._ra158d593dStep12()
}
func (__ractx *_ra158d593dCtx) _ra158d593dIf9() {
	if __ractx._ra158d593dCond10() {
		__ractx._ra158d593dThen11()
	}
}
func (__ractx *_ra158d593dCtx) _ra158d593dLoop8() {
	__ractx._ra158d593dIf9()
}
func (__ractx *_ra158d593dCtx) _ra158d593dRange6() {
	__ractx._ra158d593dRangeValue7()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra158d593dRunLoop(2, func() {
			__ractx._ra158d593dLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra158d593dCtx) execute() {
	__ractx._ra158d593dStep1()
	__ractx._ra158d593dRange2()
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._ra158d593dRange6()
	{
		__ractx.t2 = __ractx.v5
		panic(_ra158d593dReturn)
	}
}

var _ra158d593dReturn = &struct{}{}
