package bash

func (__ractx *_raa210684cCtx) _raa210684cIf1() {
	if __ractx._raa210684cCond2() {
		__ractx._raa210684cThen3()
	}
}
func (__ractx *_raa210684cCtx) _raa210684cStep4() {
	__ractx.v2, __ractx.v3 = __ractx.v0.mount.Glob(__ractx.v0.cwd, __ractx.v1)
}
func (__ractx *_raa210684cCtx) _raa210684cCond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa210684cCtx) _raa210684cThen7() {
	{
		panic(_raa210684cReturn)
	}
}
func (__ractx *_raa210684cCtx) _raa210684cIf5() {
	if __ractx._raa210684cCond6() {
		__ractx._raa210684cThen7()
	}
}
func (__ractx *_raa210684cCtx) _raa210684cStep8() {
	__ractx.v4, __ractx.v3 = __ractx.v0.world.List()
}
func (__ractx *_raa210684cCtx) _raa210684cCond10() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa210684cCtx) _raa210684cThen11() {
	{
		panic(_raa210684cReturn)
	}
}
func (__ractx *_raa210684cCtx) _raa210684cIf9() {
	if __ractx._raa210684cCond10() {
		__ractx._raa210684cThen11()
	}
}
func (__ractx *_raa210684cCtx) _raa210684cRangeValue13() {
	__ractx.t7 = __ractx.v4
}
func (__ractx *_raa210684cCtx) _raa210684cCond16() bool {
	return globMatch(__ractx.v2, __ractx.v5)
}
func (__ractx *_raa210684cCtx) _raa210684cStep18() {
	__ractx.v0.seen[__ractx.v5] = true
}
func (__ractx *_raa210684cCtx) _raa210684cThen17() {
	__ractx._raa210684cStep18()
}
func (__ractx *_raa210684cCtx) _raa210684cIf15() {
	if __ractx._raa210684cCond16() {
		__ractx._raa210684cThen17()
	}
}
func (__ractx *_raa210684cCtx) _raa210684cLoop14() {
	__ractx._raa210684cIf15()
}
func (__ractx *_raa210684cCtx) _raa210684cRange12() {
	__ractx._raa210684cRangeValue13()
	for _, __ractx.v5 = range __ractx.t7 {
		if _raa210684cRunLoop(1, func() {
			__ractx._raa210684cLoop14()
		}) {
			return
		}
	}
}
func (__ractx *_raa210684cCtx) execute() {
	__ractx._raa210684cIf1()
	__ractx._raa210684cStep4()
	__ractx._raa210684cIf5()
	__ractx._raa210684cStep8()
	__ractx._raa210684cIf9()
	__ractx._raa210684cRange12()
}

var _raa210684cReturn = &struct{}{}

type _raa210684cLoop struct {
	id        int
	breakLoop bool
}

func _raa210684cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
