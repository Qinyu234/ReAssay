package bash

import (
	"errors"
	"strings"
)

func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep18() {
	__ractx.v6++
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCond20() bool {
	return __ractx.v6 >= len(__ractx.v0) || __ractx.v0[__ractx.v6] == ""
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fThen21() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("find -name needs a glob")
		panic(_ra2a16ff5fReturn)
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fIf19() {
	if __ractx._ra2a16ff5fCond20() {
		__ractx._ra2a16ff5fThen21()
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep22() {
	__ractx.v3.glob = __ractx.v0[__ractx.v6]
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep23() {
	__ractx.v5 = true
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCaseBody11() {
	__ractx._ra2a16ff5fIf12()
	__ractx._ra2a16ff5fIf15()
	__ractx._ra2a16ff5fStep18()
	__ractx._ra2a16ff5fIf19()
	__ractx._ra2a16ff5fStep22()
	__ractx._ra2a16ff5fStep23()
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCase24() bool {
	return strings.HasPrefix(__ractx.v7, "-") && __ractx.v7 != "-"
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCaseBody25() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("find supports only -name GLOB")
		panic(_ra2a16ff5fReturn)
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCond28() bool {
	return __ractx.v4 || __ractx.v5
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fThen29() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("find takes one path")
		panic(_ra2a16ff5fReturn)
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fIf27() {
	if __ractx._ra2a16ff5fCond28() {
		__ractx._ra2a16ff5fThen29()
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep30() {
	__ractx.v3.path = __ractx.v7
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fStep31() {
	__ractx.v4 = true
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fSwitchDefault26() {
	__ractx._ra2a16ff5fIf27()
	__ractx._ra2a16ff5fStep30()
	__ractx._ra2a16ff5fStep31()
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCase32() {
	if __ractx._ra2a16ff5fCase24() {
		__ractx._ra2a16ff5fCaseBody25()
		return
	} else {
		__ractx._ra2a16ff5fSwitchDefault26()
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fCase33() {
	if __ractx._ra2a16ff5fCase10() {
		__ractx._ra2a16ff5fCaseBody11()
		return
	} else {
		__ractx._ra2a16ff5fCase32()
	}
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fSwitch9() {
	__ractx._ra2a16ff5fCase33()
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fLoop7() {
	__ractx._ra2a16ff5fStep8()
	__ractx._ra2a16ff5fSwitch9()
}
