package bash

import "errors"

func (__ractx *_racf3d3bbdCtx) _racf3d3bbdThen8() {
	panic(_racf3d3bbdLoop{id: 1, breakLoop: true})
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdIf6() {
	if __ractx._racf3d3bbdCond7() {
		__ractx._racf3d3bbdThen8()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdRangeValue10() {
	__ractx.t10 = __ractx.v5[1:]
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase13() bool {
	return __ractx.t11 == 'n'
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep15() {
	__ractx.v3.lineNumbers = true
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCaseBody14() {
	__ractx._racf3d3bbdStep15()
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase16() bool {
	return __ractx.t11 == 'i'
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep18() {
	__ractx.v3.ignoreCase = true
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCaseBody17() {
	__ractx._racf3d3bbdStep18()
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase19() bool {
	return __ractx.t11 == 'v'
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep21() {
	__ractx.v3.invert = true
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCaseBody20() {
	__ractx._racf3d3bbdStep21()
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase22() bool {
	return _racf3d3bbdAny(func() bool {
		return __ractx.t11 == 'r'
	}, func() bool {
		return __ractx.t11 == 'R'
	})
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCaseBody23() {
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdSwitchDefault24() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("grep supports only -n/-i/-v/-r")
		panic(_racf3d3bbdReturn)
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase25() {
	if __ractx._racf3d3bbdCase22() {
		__ractx._racf3d3bbdCaseBody23()
		return
	} else {
		__ractx._racf3d3bbdSwitchDefault24()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase26() {
	if __ractx._racf3d3bbdCase19() {
		__ractx._racf3d3bbdCaseBody20()
		return
	} else {
		__ractx._racf3d3bbdCase25()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase27() {
	if __ractx._racf3d3bbdCase16() {
		__ractx._racf3d3bbdCaseBody17()
		return
	} else {
		__ractx._racf3d3bbdCase26()
	}
}
