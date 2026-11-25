package codemode

import "reassay/bash"

func compileStages(userID string, script *bash.Script) (result1 []Stage, result2 error) {
	__ractx := &_ra6a73bfbaCtx{v0: userID, v1: script}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra6a73bfbaRecoverReturn(value)
	}()
	defer func() {
		_ra6a73bfbaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6a73bfbaCtx struct {
	v0     string
	v1     *bash.Script
	t2     []Stage
	t3     error
	v4     []Stage
	v5     int
	v6     bash.Atom
	v7     Stage
	v8     error
	defers []func()
	t10    []bash.Atom
}

func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaCond2() bool {
	return len(__ractx.v1.Atoms) == 0
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaThen3() {
	{
		__ractx.t2, __ractx.t3 = nil, errNoCommands
		panic(_ra6a73bfbaReturn)
	}
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaIf1() {
	if __ractx._ra6a73bfbaCond2() {
		__ractx._ra6a73bfbaThen3()
	}
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaStep4() {
	__ractx.v4 = make([]Stage, 0, len(__ractx.v1.Atoms))
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaRangeValue6() {
	__ractx.t10 = __ractx.v1.Atoms
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaStep8() {
	__ractx.v7, __ractx.v8 = compileStage(__ractx.v0, __ractx.v5, __ractx.v6)
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaCond10() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaThen11() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v8
		panic(_ra6a73bfbaReturn)
	}
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaIf9() {
	if __ractx._ra6a73bfbaCond10() {
		__ractx._ra6a73bfbaThen11()
	}
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaStep12() {
	__ractx.v4 = append(__ractx.v4, __ractx.v7)
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaLoop7() {
	__ractx._ra6a73bfbaStep8()
	__ractx._ra6a73bfbaIf9()
	__ractx._ra6a73bfbaStep12()
}
func (__ractx *_ra6a73bfbaCtx) _ra6a73bfbaRange5() {
	__ractx._ra6a73bfbaRangeValue6()
	for __ractx.v5, __ractx.v6 = range __ractx.t10 {
		if _ra6a73bfbaRunLoop(1, func() {
			__ractx._ra6a73bfbaLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra6a73bfbaCtx) execute() {
	__ractx._ra6a73bfbaIf1()
	__ractx._ra6a73bfbaStep4()
	__ractx._ra6a73bfbaRange5()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra6a73bfbaReturn)
	}
}

var _ra6a73bfbaReturn = &struct{}{}
