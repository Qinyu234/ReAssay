package perm

import (
	"fmt"
	"strings"
)

type _ra38d532c8Ctx struct {
	v0     string
	v1     string
	t2     error
	v3     []string
	v4     []string
	v5     int
	defers []func()
	t7     []string
}

func (__ractx *_ra38d532c8Ctx) _ra38d532c8Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Then3() {
	{
		__ractx.t2 = nil
		panic(_ra38d532c8Return)
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8If1() {
	if __ractx._ra38d532c8Cond2() {
		__ractx._ra38d532c8Then3()
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Cond5() bool {
	return __ractx.v1 == __ractx.v0
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Then6() {
	{
		__ractx.t2 = nil
		panic(_ra38d532c8Return)
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8If4() {
	if __ractx._ra38d532c8Cond5() {
		__ractx._ra38d532c8Then6()
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Step7() {
	__ractx.v3 = strings.Split(__ractx.v0, "/")
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Step8() {
	__ractx.v4 = strings.Split(__ractx.v1, "/")
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Cond10() bool {
	return len(__ractx.v4) < len(__ractx.v3)
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Then11() {
	{
		__ractx.t2 = fmt.Errorf("permission escalation: the path scope %q is wider than the p"+
			"arent path scope %q", __ractx.v1, __ractx.v0)
		panic(_ra38d532c8Return)
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8If9() {
	if __ractx._ra38d532c8Cond10() {
		__ractx._ra38d532c8Then11()
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8RangeValue13() {
	__ractx.t7 = __ractx.v3
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Cond16() bool {
	return __ractx.v4[__ractx.v5] != __ractx.v3[__ractx.v5]
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Then17() {
	{
		__ractx.t2 = fmt.Errorf("permission escalation: the path scope %q is not within the p"+
			"arent path scope %q", __ractx.v1, __ractx.v0)
		panic(_ra38d532c8Return)
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8If15() {
	if __ractx._ra38d532c8Cond16() {
		__ractx._ra38d532c8Then17()
	}
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Loop14() {
	__ractx._ra38d532c8If15()
}
func (__ractx *_ra38d532c8Ctx) _ra38d532c8Range12() {
	__ractx._ra38d532c8RangeValue13()
	for __ractx.v5 = range __ractx.t7 {
		if _ra38d532c8RunLoop(1, func() {
			__ractx._ra38d532c8Loop14()
		}) {
			return
		}
	}
}
