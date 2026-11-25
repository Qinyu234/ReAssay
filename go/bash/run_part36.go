package bash

import "sort"

func (__ractx *_ra5b25dafCtx) _ra5b25dafCase3() bool {
	return __ractx.t19 == "cat"
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody4() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v0, nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase5() bool {
	return __ractx.t19 == "grep"
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRangeValue8() {
	__ractx.t20 = __ractx.v4
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCond11() bool {
	return lineMatches(__ractx.v6, __ractx.v1.needle, __ractx.v1.grep)
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep13() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6)
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafThen12() {
	__ractx._ra5b25dafStep13()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafIf10() {
	if __ractx._ra5b25dafCond11() {
		__ractx._ra5b25dafThen12()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafLoop9() {
	__ractx._ra5b25dafIf10()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRange7() {
	__ractx._ra5b25dafRangeValue8()
	for _, __ractx.v6 = range __ractx.t20 {
		if _ra5b25dafRunLoop(1, func() {
			__ractx._ra5b25dafLoop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody6() {
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._ra5b25dafRange7()
	{
		__ractx.t2, __ractx.t3 = joinLines(__ractx.v5), nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase14() bool {
	return __ractx.t19 == "sort"
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep16() {
	__ractx.v7 = append([]string(nil), __ractx.v4...)
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCond18() bool {
	return __ractx.v1.ordered
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep20() {
	sort.SliceStable(__ractx.v7, func(a, b int) bool {
		left, right := numericPrefix(__ractx.v7[a]), numericPrefix(__ractx.v7[b])
		if __ractx.v1.reverse {
			return left > right
		}
		return left < right
	})
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafThen19() {
	__ractx._ra5b25dafStep20()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafIf17() {
	if __ractx._ra5b25dafCond18() {
		__ractx._ra5b25dafThen19()
		return
	} else {
		__ractx._ra5b25dafElse21()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCond23() bool {
	return __ractx.v1.reverse
}
