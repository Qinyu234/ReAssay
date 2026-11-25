package bash

import "reassay/world"

func (__ractx *_ra10a48f34Ctx) _ra10a48f34Loop11() {
	__ractx._ra10a48f34If12()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Range9() {
	__ractx._ra10a48f34RangeValue10()
	for _, __ractx.v3 = range __ractx.t8 {
		if _ra10a48f34RunLoop(2, func() {
			__ractx._ra10a48f34Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34RangeValue17() {
	__ractx.t9 = Operators()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Cond20() bool {
	return !documented(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Step22() {
	__ractx.v0.Errorf("operator %s is not documented in docs/ARCHITECTURE.md", __ractx.v4)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Then21() {
	__ractx._ra10a48f34Step22()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34If19() {
	if __ractx._ra10a48f34Cond20() {
		__ractx._ra10a48f34Then21()
	}
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Loop18() {
	__ractx._ra10a48f34If19()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Range16() {
	__ractx._ra10a48f34RangeValue17()
	for _, __ractx.v4 = range __ractx.t9 {
		if _ra10a48f34RunLoop(3, func() {
			__ractx._ra10a48f34Loop18()
		}) {
			return
		}
	}
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34RangeValue24() {
	__ractx.t10 = world.Kinds()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Cond27() bool {
	return !documented(__ractx.v1, string(__ractx.v5))
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Step29() {
	__ractx.v0.Errorf("instruction kind %s is not documented in docs/ARCHITECTURE.md", __ractx.v5)
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Then28() {
	__ractx._ra10a48f34Step29()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34If26() {
	if __ractx._ra10a48f34Cond27() {
		__ractx._ra10a48f34Then28()
	}
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Loop25() {
	__ractx._ra10a48f34If26()
}
func (__ractx *_ra10a48f34Ctx) _ra10a48f34Range23() {
	__ractx._ra10a48f34RangeValue24()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra10a48f34RunLoop(4, func() {
			__ractx._ra10a48f34Loop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra10a48f34Ctx) execute() {
	__ractx._ra10a48f34Step1()
	__ractx._ra10a48f34Range2()
	__ractx._ra10a48f34Range9()
	__ractx._ra10a48f34Range16()
	__ractx._ra10a48f34Range23()
}

var _ra10a48f34Return = &struct{}{}

type _ra10a48f34Loop struct {
	id        int
	breakLoop bool
}
