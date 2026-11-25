package main

import (
	"fmt"
	"strings"
)

func (__ractx *_ra935f274Ctx) _ra935f274Step8() {
	__ractx.v3 = make([]string, 0, len(__ractx.v0.FsAtoms))
}
func (__ractx *_ra935f274Ctx) _ra935f274RangeValue10() {
	__ractx.t6 = __ractx.v0.FsAtoms
}
func (__ractx *_ra935f274Ctx) _ra935f274Case13() bool {
	return __ractx.v4.Skipped
}
func (__ractx *_ra935f274Ctx) _ra935f274Step15() {
	__ractx.v3 = append(__ractx.v3, fmt.Sprintf("%d·skipped", __ractx.v4.Stage))
}
func (__ractx *_ra935f274Ctx) _ra935f274CaseBody14() {
	__ractx._ra935f274Step15()
}
func (__ractx *_ra935f274Ctx) _ra935f274Case16() bool {
	return __ractx.v4.Seq > 0
}
func (__ractx *_ra935f274Ctx) _ra935f274Step18() {
	__ractx.v3 = append(__ractx.v3, fmt.Sprintf("%d→#%d", __ractx.v4.Stage, __ractx.v4.Seq))
}
func (__ractx *_ra935f274Ctx) _ra935f274CaseBody17() {
	__ractx._ra935f274Step18()
}
func (__ractx *_ra935f274Ctx) _ra935f274Step20() {
	__ractx.v3 = append(__ractx.v3, fmt.Sprintf("%d·read-only", __ractx.v4.Stage))
}
func (__ractx *_ra935f274Ctx) _ra935f274SwitchDefault19() {
	__ractx._ra935f274Step20()
}
func (__ractx *_ra935f274Ctx) _ra935f274Case21() {
	if __ractx._ra935f274Case16() {
		__ractx._ra935f274CaseBody17()
		return
	} else {
		__ractx._ra935f274SwitchDefault19()
	}
}
func (__ractx *_ra935f274Ctx) _ra935f274Case22() {
	if __ractx._ra935f274Case13() {
		__ractx._ra935f274CaseBody14()
		return
	} else {
		__ractx._ra935f274Case21()
	}
}
func (__ractx *_ra935f274Ctx) _ra935f274Switch12() {
	__ractx._ra935f274Case22()
}
func (__ractx *_ra935f274Ctx) _ra935f274Loop11() {
	__ractx._ra935f274Switch12()
}
func (__ractx *_ra935f274Ctx) _ra935f274Range9() {
	__ractx._ra935f274RangeValue10()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra935f274RunLoop(1, func() {
			__ractx._ra935f274Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra935f274Ctx) _ra935f274Step23() {
	__ractx.v2 = append(__ractx.v2, strings.Join(__ractx.v3, " "))
}
func (__ractx *_ra935f274Ctx) _ra935f274Then7() {
	__ractx._ra935f274Step8()
	__ractx._ra935f274Range9()
	__ractx._ra935f274Step23()
}
func (__ractx *_ra935f274Ctx) _ra935f274If5() {
	if __ractx._ra935f274Cond6() {
		__ractx._ra935f274Then7()
	}
}
func (__ractx *_ra935f274Ctx) _ra935f274Cond25() bool {
	return len(__ractx.v0.FsChanged) > 0
}
func (__ractx *_ra935f274Ctx) _ra935f274Step27() {
	__ractx.v2 = append(__ractx.v2, strings.Join(unique(__ractx.v0.FsChanged), " "))
}
func (__ractx *_ra935f274Ctx) _ra935f274Then26() {
	__ractx._ra935f274Step27()
}
