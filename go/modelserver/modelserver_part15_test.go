package modelserver_test

import (
	"encoding/json"
	"strings"
)

func (__ractx *_ra4223e200Ctx) _ra4223e200Step5() {
	__ractx.v6 = strings.TrimSpace(__ractx.v6)
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Cond7() bool {
	return !strings.HasPrefix(__ractx.v6, "data: ")
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Then8() {
	panic(_ra4223e200Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra4223e200Ctx) _ra4223e200If6() {
	if __ractx._ra4223e200Cond7() {
		__ractx._ra4223e200Then8()
	}
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Cond10() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4223e200Ctx) _ra4223e200IfInit11() {
	__ractx.v8 = json.Unmarshal([]byte(strings.TrimPrefix(__ractx.v6, "data: ")), &__ractx.v7)
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Step13() {
	__ractx.v0.Fatalf("cannot read SSE frame: %v (%s)", __ractx.v8, __ractx.v6)
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Then12() {
	__ractx._ra4223e200Step13()
}
func (__ractx *_ra4223e200Ctx) _ra4223e200If9() {
	__ractx._ra4223e200IfInit11()
	if __ractx._ra4223e200Cond10() {
		__ractx._ra4223e200Then12()
	}
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Cond15() bool {
	return __ractx.v7.Delta != ""
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Step17() {
	__ractx.v4 = append(__ractx.v4, __ractx.v7.Delta)
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Then16() {
	__ractx._ra4223e200Step17()
}
func (__ractx *_ra4223e200Ctx) _ra4223e200If14() {
	if __ractx._ra4223e200Cond15() {
		__ractx._ra4223e200Then16()
	}
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Cond19() bool {
	return __ractx.v7.Done
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Step21() {
	__ractx.v9 = __ractx.v7
	__ractx.v5 = &__ractx.v9
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Then20() {
	__ractx._ra4223e200Step21()
}
func (__ractx *_ra4223e200Ctx) _ra4223e200If18() {
	if __ractx._ra4223e200Cond19() {
		__ractx._ra4223e200Then20()
	}
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Loop4() {
	__ractx._ra4223e200Step5()
	__ractx._ra4223e200If6()
	{
		__ractx.v7 = *new(sseFrame)
	}
	__ractx._ra4223e200If9()
	__ractx._ra4223e200If14()
	__ractx._ra4223e200If18()
}
func (__ractx *_ra4223e200Ctx) _ra4223e200Range2() {
	__ractx._ra4223e200RangeValue3()
	for _, __ractx.v6 = range __ractx.t11 {
		if _ra4223e200RunLoop(1, func() {
			__ractx._ra4223e200Loop4()
		}) {
			return
		}
	}
}
