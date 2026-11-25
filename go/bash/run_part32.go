package bash

import "fmt"

func (__ractx *_ra5309f706Ctx) _ra5309f706Cond17() bool {
	return __ractx.v13 < len(__ractx.v9)
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step19() {
	__ractx.v14, __ractx.v16 = __ractx.v9[__ractx.v13], true
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Then18() {
	__ractx._ra5309f706Step19()
}
func (__ractx *_ra5309f706Ctx) _ra5309f706If16() {
	if __ractx._ra5309f706Cond17() {
		__ractx._ra5309f706Then18()
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Cond21() bool {
	return __ractx.v13 < len(__ractx.v10)
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step23() {
	__ractx.v15, __ractx.v17 = __ractx.v10[__ractx.v13], true
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Then22() {
	__ractx._ra5309f706Step23()
}
func (__ractx *_ra5309f706Ctx) _ra5309f706If20() {
	if __ractx._ra5309f706Cond21() {
		__ractx._ra5309f706Then22()
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Cond25() bool {
	return _raAll(func() bool {
		return __ractx.v16
	}, func() bool {
		return __ractx.v17
	}, func() bool {
		return __ractx.v14 == __ractx.v15
	})
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Then26() {
	panic(_ra5309f706Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra5309f706Ctx) _ra5309f706If24() {
	if __ractx._ra5309f706Cond25() {
		__ractx._ra5309f706Then26()
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step27() {
	__ractx.v11 = append(__ractx.v11, fmt.Sprintf("%d\t<%s\t>%s", __ractx.v13+1, __ractx.v14, __ractx.v15))
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Loop15() {
	{
		__ractx.v14 = *new(string)
		__ractx.v15 = *new(string)
	}
	{
		__ractx.v16 = *new(bool)
		__ractx.v17 = *new(bool)
	}
	__ractx._ra5309f706If16()
	__ractx._ra5309f706If20()
	__ractx._ra5309f706If24()
	__ractx._ra5309f706Step27()
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Post28() {
	__ractx.v13++
}
func (__ractx *_ra5309f706Ctx) _ra5309f706For12() {
	__ractx._ra5309f706Init13()
	for __ractx._ra5309f706Cond14() {
		if _ra5309f706RunLoop(1, func() {
			__ractx._ra5309f706Loop15()
		}) {
			return
		}
		__ractx._ra5309f706Post28()
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Cond30() bool {
	return len(__ractx.v11) == 0
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Then31() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = "identical\n", nil, nil
		panic(_ra5309f706Return)
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706If29() {
	if __ractx._ra5309f706Cond30() {
		__ractx._ra5309f706Then31()
	}
}
