package bash

import (
	"fmt"
	"sort"
)

func (__ractx *_ra5b25dafCtx) _ra5b25dafStep25() {
	sort.Sort(sort.Reverse(sort.StringSlice(__ractx.v7)))
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafThen24() {
	__ractx._ra5b25dafStep25()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafIf22() {
	if __ractx._ra5b25dafCond23() {
		__ractx._ra5b25dafThen24()
		return
	} else {
		__ractx._ra5b25dafElse26()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep27() {
	sort.Strings(__ractx.v7)
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafElse26() {
	__ractx._ra5b25dafStep27()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafElse21() {
	__ractx._ra5b25dafIf22()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody15() {
	__ractx._ra5b25dafStep16()
	__ractx._ra5b25dafIf17()
	{
		__ractx.t2, __ractx.t3 = joinLines(__ractx.v7), nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase28() bool {
	return __ractx.t19 == "uniq"
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep30() {
	__ractx.v9 = ""
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep31() {
	__ractx.v10 = 0
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep32() {
	__ractx.v11 = func() {
		if __ractx.v10 == 0 {
			return
		}
		if __ractx.v1.counted {
			__ractx.v8 = append(__ractx.v8, fmt.Sprintf("%d %s", __ractx.v10, __ractx.v9))
		} else {
			__ractx.v8 = append(__ractx.v8, __ractx.v9)
		}
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRangeValue34() {
	__ractx.t21 = __ractx.v4
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCond37() bool {
	return __ractx.v10 > 0 && __ractx.v12 == __ractx.v9
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep39() {
	__ractx.v10++
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafThen38() {
	__ractx._ra5b25dafStep39()
	panic(_ra5b25dafLoop{id: 2, breakLoop: false})
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafIf36() {
	if __ractx._ra5b25dafCond37() {
		__ractx._ra5b25dafThen38()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep40() {
	__ractx.v11()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep41() {
	__ractx.v9, __ractx.v10 = __ractx.v12, 1
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafLoop35() {
	__ractx._ra5b25dafIf36()
	__ractx._ra5b25dafStep40()
	__ractx._ra5b25dafStep41()
}
