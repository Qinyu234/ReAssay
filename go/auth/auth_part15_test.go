package auth

import "testing"

func checkFieldSet(t *testing.T, owner string, fields, want map[string]bool) {
	__ractx := &_ra6db9cdc2Ctx{v0: t, v1: owner, v2: fields, v3: want}
	defer func() {
		value := recover()
		_ra6db9cdc2RecoverReturn(value)
	}()
	defer func() {
		_ra6db9cdc2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6db9cdc2Ctx struct {
	v0     *testing.T
	v1     string
	v2     map[string]bool
	v3     map[string]bool
	v4     string
	v5     string
	defers []func()
	t7     map[string]bool
	t8     map[string]bool
}

func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2RangeValue3() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Cond6() bool {
	return !__ractx.v3[__ractx.v4]
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Step8() {
	__ractx.v0.Errorf("field outside the spec on %s: %s", __ractx.v1, __ractx.v4)
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Then7() {
	__ractx._ra6db9cdc2Step8()
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2If5() {
	if __ractx._ra6db9cdc2Cond6() {
		__ractx._ra6db9cdc2Then7()
	}
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Loop4() {
	__ractx._ra6db9cdc2If5()
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Range2() {
	__ractx._ra6db9cdc2RangeValue3()
	for __ractx.v4 = range __ractx.t7 {
		if _ra6db9cdc2RunLoop(1, func() {
			__ractx._ra6db9cdc2Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2RangeValue10() {
	__ractx.t8 = __ractx.v3
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Cond13() bool {
	return !__ractx.v2[__ractx.v5]
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Step15() {
	__ractx.v0.Errorf("missing field on %s: %s", __ractx.v1, __ractx.v5)
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Then14() {
	__ractx._ra6db9cdc2Step15()
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2If12() {
	if __ractx._ra6db9cdc2Cond13() {
		__ractx._ra6db9cdc2Then14()
	}
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Loop11() {
	__ractx._ra6db9cdc2If12()
}
func (__ractx *_ra6db9cdc2Ctx) _ra6db9cdc2Range9() {
	__ractx._ra6db9cdc2RangeValue10()
	for __ractx.v5 = range __ractx.t8 {
		if _ra6db9cdc2RunLoop(2, func() {
			__ractx._ra6db9cdc2Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra6db9cdc2Ctx) execute() {
	__ractx._ra6db9cdc2Step1()
	__ractx._ra6db9cdc2Range2()
	__ractx._ra6db9cdc2Range9()
}
