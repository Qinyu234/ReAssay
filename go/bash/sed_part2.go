package bash

import (
	"strconv"
	"strings"
)

func (__ractx *_ra1e098199Ctx) _ra1e098199For6() {
	for __ractx._ra1e098199Cond7() {
		if _ra1e098199RunLoop(1, func() {
			__ractx._ra1e098199Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond11() bool {
	return __ractx.v3 == 0
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then12() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedAddress
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If10() {
	if __ractx._ra1e098199Cond11() {
		__ractx._ra1e098199Then12()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step13() {
	__ractx.v4, __ractx.v5 = strconv.ParseUint(__ractx.v0[:__ractx.v3], 10, 64)
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond15() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then16() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedBadLine
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If14() {
	if __ractx._ra1e098199Cond15() {
		__ractx._ra1e098199Then16()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond18() bool {
	return __ractx.v4 == 0
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Then19() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedZeroLine
		panic(_ra1e098199Return)
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199If17() {
	if __ractx._ra1e098199Cond18() {
		__ractx._ra1e098199Then19()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step20() {
	__ractx.v6 = __ractx.v0[__ractx.v3:]
	__ractx.v7 = __ractx.v4
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond22() bool {
	return strings.HasPrefix(__ractx.v6, ",")
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step24() {
	__ractx.v6 = __ractx.v6[1:]
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step25() {
	__ractx.v8 = 0
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Cond27() bool {
	return _raAll(func() bool {
		return __ractx.v8 < len(__ractx.v6)
	}, func() bool {
		return __ractx.v6[__ractx.v8] >= '0'
	}, func() bool {
		return __ractx.v6[__ractx.v8] <= '9'
	})
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Step29() {
	__ractx.v8++
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Loop28() {
	__ractx._ra1e098199Step29()
}
func (__ractx *_ra1e098199Ctx) _ra1e098199For26() {
	for __ractx._ra1e098199Cond27() {
		if _ra1e098199RunLoop(2, func() {
			__ractx._ra1e098199Loop28()
		}) {
			return
		}
	}
}
