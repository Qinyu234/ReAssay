package auth

import "fmt"

func (__ractx *_ra3980ddedCtx) _ra3980ddedIf10() {
	__ractx._ra3980ddedIfInit12()
	if __ractx._ra3980ddedCond11() {
		__ractx._ra3980ddedThen13()
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedLoop9() {
	__ractx._ra3980ddedIf10()
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedRange7() {
	__ractx._ra3980ddedRangeValue8()
	for _, __ractx.v3 = range __ractx.t9 {
		if _ra3980ddedRunLoop(1, func() {
			__ractx._ra3980ddedLoop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedRangeValue15() {
	__ractx.t10 = __ractx.v0.Write
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedCond18() bool {
	return !__ractx.v6
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedIfInit19() {
	_, __ractx.v6 = parsePattern(__ractx.v5)
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedThen20() {
	{
		__ractx.t1, __ractx.t2 = Rights{},
			fmt.Errorf("invalid grant: write path pattern %q is not a valid world-ro"+"ot-relative pattern", __ractx.v5)
		panic(_ra3980ddedReturn)
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedIf17() {
	__ractx._ra3980ddedIfInit19()
	if __ractx._ra3980ddedCond18() {
		__ractx._ra3980ddedThen20()
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedLoop16() {
	__ractx._ra3980ddedIf17()
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedRange14() {
	__ractx._ra3980ddedRangeValue15()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra3980ddedRunLoop(2, func() {
			__ractx._ra3980ddedLoop16()
		}) {
			return
		}
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedRangeValue22() {
	__ractx.t11 = __ractx.v0.Exec
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedCond25() bool {
	return !validExecName(__ractx.v7)
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedThen26() {
	{
		__ractx.t1, __ractx.t2 = Rights{},
			fmt.Errorf("invalid grant: program name %q must be a bare name with no path separators", __ractx.v7)
		panic(_ra3980ddedReturn)
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedIf24() {
	if __ractx._ra3980ddedCond25() {
		__ractx._ra3980ddedThen26()
	}
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedLoop23() {
	__ractx._ra3980ddedIf24()
}
func (__ractx *_ra3980ddedCtx) _ra3980ddedRange21() {
	__ractx._ra3980ddedRangeValue22()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra3980ddedRunLoop(3, func() {
			__ractx._ra3980ddedLoop23()
		}) {
			return
		}
	}
}
