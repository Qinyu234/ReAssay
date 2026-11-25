package bash

import "errors"

func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCase28() {
	if __ractx._racf3d3bbdCase13() {
		__ractx._racf3d3bbdCaseBody14()
		return
	} else {
		__ractx._racf3d3bbdCase27()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdSwitch12() {
	__ractx.t11 = __ractx.v6
	__ractx._racf3d3bbdCase28()
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdLoop11() {
	__ractx._racf3d3bbdSwitch12()
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdRange9() {
	__ractx._racf3d3bbdRangeValue10()
	for _, __ractx.v6 = range __ractx.t10 {
		if _racf3d3bbdRunLoop(2, func() {
			__ractx._racf3d3bbdLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdLoop4() {
	__ractx._racf3d3bbdStep5()
	__ractx._racf3d3bbdIf6()
	__ractx._racf3d3bbdRange9()
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdPost29() {
	__ractx.v4++
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdFor2() {
	for __ractx._racf3d3bbdCond3() {
		if _racf3d3bbdRunLoop(1, func() {
			__ractx._racf3d3bbdLoop4()
		}) {
			return
		}
		__ractx._racf3d3bbdPost29()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep30() {
	__ractx.v7 = __ractx.v0[__ractx.v4:]
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCond32() bool {
	return _raAny(func() bool {
		return len(__ractx.v7) == 0
	}, func() bool {
		return len(__ractx.v7) > 2
	}, func() bool {
		return __ractx.v7[0] == ""
	})
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdThen33() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("grep needs PATTERN [GLOB]")
		panic(_racf3d3bbdReturn)
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdIf31() {
	if __ractx._racf3d3bbdCond32() {
		__ractx._racf3d3bbdThen33()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep34() {
	__ractx.v8 = &step{kind: stepGrep, needle: __ractx.v7[0], grep: __ractx.v3}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCond36() bool {
	return len(__ractx.v7) == 2
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCond39() bool {
	return __ractx.v7[1] == ""
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdThen40() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("grep needs PATTERN [GLOB]")
		panic(_racf3d3bbdReturn)
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdIf38() {
	if __ractx._racf3d3bbdCond39() {
		__ractx._racf3d3bbdThen40()
	}
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep41() {
	__ractx.v8.glob = __ractx.v7[1]
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdThen37() {
	__ractx._racf3d3bbdIf38()
	__ractx._racf3d3bbdStep41()
}
