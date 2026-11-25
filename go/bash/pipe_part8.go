package bash

import "errors"

func (__ractx *_ra58cc867aCtx) _ra58cc867aCase17() bool {
	return __ractx.t9 == 'i'
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aStep19() {
	__ractx.v3.grep.ignoreCase = true
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCaseBody18() {
	__ractx._ra58cc867aStep19()
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCase20() bool {
	return __ractx.t9 == 'v'
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aStep22() {
	__ractx.v3.grep.invert = true
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCaseBody21() {
	__ractx._ra58cc867aStep22()
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aSwitchDefault23() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("grep flag not supported in a pipe")
		panic(_ra58cc867aReturn)
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCase24() {
	if __ractx._ra58cc867aCase20() {
		__ractx._ra58cc867aCaseBody21()
		return
	} else {
		__ractx._ra58cc867aSwitchDefault23()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCase25() {
	if __ractx._ra58cc867aCase17() {
		__ractx._ra58cc867aCaseBody18()
		return
	} else {
		__ractx._ra58cc867aCase24()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCase26() {
	if __ractx._ra58cc867aCase14() {
		__ractx._ra58cc867aCaseBody15()
		return
	} else {
		__ractx._ra58cc867aCase25()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aSwitch13() {
	__ractx.t9 = __ractx.v6
	__ractx._ra58cc867aCase26()
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aLoop12() {
	__ractx._ra58cc867aSwitch13()
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aRange10() {
	__ractx._ra58cc867aRangeValue11()
	for _, __ractx.v6 = range __ractx.t8 {
		if _ra58cc867aRunLoop(2, func() {
			__ractx._ra58cc867aLoop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aLoop5() {
	__ractx._ra58cc867aStep6()
	__ractx._ra58cc867aIf7()
	__ractx._ra58cc867aRange10()
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aPost27() {
	__ractx.v4++
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aFor3() {
	for __ractx._ra58cc867aCond4() {
		if _ra58cc867aRunLoop(1, func() {
			__ractx._ra58cc867aLoop5()
		}) {
			return
		}
		__ractx._ra58cc867aPost27()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCond29() bool {
	return len(__ractx.v0)-__ractx.v4 != 1
}
