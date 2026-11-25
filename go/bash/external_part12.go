package bash

import (
	"os"
	"strings"
)

func (__ractx *_ra894a20f2Ctx) _ra894a20f2Range12() {
	__ractx._ra894a20f2RangeValue13()
	for _, __ractx.v6 = range __ractx.t18 {
		if _ra894a20f2RunLoop(1, func() {
			__ractx._ra894a20f2Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step20() {
	__ractx.v10 = make([]string, 0, len(os.Environ())+len(__ractx.v5))
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2RangeValue22() {
	__ractx.t19 = os.Environ()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step24() {
	__ractx.v12, _, __ractx.v13 = strings.Cut(__ractx.v11, "=")
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Cond26() bool {
	return __ractx.v13
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Cond29() bool {
	return __ractx.v14
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2IfInit30() {
	_, __ractx.v14 = __ractx.v5[strings.ToUpper(__ractx.v12)]
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Then31() {
	panic(_ra894a20f2Loop{id: 2, breakLoop: false})
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2If28() {
	__ractx._ra894a20f2IfInit30()
	if __ractx._ra894a20f2Cond29() {
		__ractx._ra894a20f2Then31()
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Then27() {
	__ractx._ra894a20f2If28()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2If25() {
	if __ractx._ra894a20f2Cond26() {
		__ractx._ra894a20f2Then27()
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step32() {
	__ractx.v10 = append(__ractx.v10, __ractx.v11)
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Loop23() {
	__ractx._ra894a20f2Step24()
	__ractx._ra894a20f2If25()
	__ractx._ra894a20f2Step32()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Range21() {
	__ractx._ra894a20f2RangeValue22()
	for _, __ractx.v11 = range __ractx.t19 {
		if _ra894a20f2RunLoop(2, func() {
			__ractx._ra894a20f2Loop23()
		}) {
			return
		}
	}
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2RangeValue34() {
	__ractx.t20 = __ractx.v5
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Step36() {
	__ractx.v10 = append(__ractx.v10, __ractx.v15+"="+__ractx.v16)
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Loop35() {
	__ractx._ra894a20f2Step36()
}
func (__ractx *_ra894a20f2Ctx) _ra894a20f2Range33() {
	__ractx._ra894a20f2RangeValue34()
	for __ractx.v15, __ractx.v16 = range __ractx.t20 {
		if _ra894a20f2RunLoop(3, func() {
			__ractx._ra894a20f2Loop35()
		}) {
			return
		}
	}
}
