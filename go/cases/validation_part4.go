package cases

import (
	"fmt"
	"strings"
)

func (__ractx *_ra540dfc14Ctx) _ra540dfc14Then15() {
	{
		__ractx.t1 = fmt.Errorf("%s: unsafe source path %q", __ractx.v0.ID, __ractx.v3)
		panic(_ra540dfc14Return)
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14If13() {
	if __ractx._ra540dfc14Cond14() {
		__ractx._ra540dfc14Then15()
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Loop12() {
	__ractx._ra540dfc14If13()
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Range10() {
	__ractx._ra540dfc14RangeValue11()
	for _, __ractx.v3 = range __ractx.t7 {
		if _ra540dfc14RunLoop(2, func() {
			__ractx._ra540dfc14Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14RangeValue17() {
	__ractx.t8 = __ractx.v0.ExcludedPaths
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Cond20() bool {
	return !safeRelative(__ractx.v4)
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Then21() {
	{
		__ractx.t1 = fmt.Errorf("%s: unsafe excluded path %q", __ractx.v0.ID, __ractx.v4)
		panic(_ra540dfc14Return)
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14If19() {
	if __ractx._ra540dfc14Cond20() {
		__ractx._ra540dfc14Then21()
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Loop18() {
	__ractx._ra540dfc14If19()
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Range16() {
	__ractx._ra540dfc14RangeValue17()
	for _, __ractx.v4 = range __ractx.t8 {
		if _ra540dfc14RunLoop(3, func() {
			__ractx._ra540dfc14Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Cond23() bool {
	return strings.TrimSpace(__ractx.v0.DeterminismNote) == ""
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14Then24() {
	{
		__ractx.t1 = fmt.Errorf("%s: determinism_note is required", __ractx.v0.ID)
		panic(_ra540dfc14Return)
	}
}
func (__ractx *_ra540dfc14Ctx) _ra540dfc14If22() {
	if __ractx._ra540dfc14Cond23() {
		__ractx._ra540dfc14Then24()
	}
}
func (__ractx *_ra540dfc14Ctx) execute() {
	__ractx._ra540dfc14If1()
	__ractx._ra540dfc14Range4()
	__ractx._ra540dfc14Range10()
	__ractx._ra540dfc14Range16()
	__ractx._ra540dfc14If22()
	{
		__ractx.t1 = nil
		panic(_ra540dfc14Return)
	}
}

var _ra540dfc14Return = &struct{}{}

type _ra540dfc14Loop struct {
	id        int
	breakLoop bool
}

func _ra540dfc14RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
