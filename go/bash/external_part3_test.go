package bash

import "strings"

func (__ractx *_ra394ef510Ctx) _ra394ef510If34() {
	if __ractx._ra394ef510Cond35() {
		__ractx._ra394ef510Then36()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step38() {
	__ractx.v9, __ractx.v10 = __ractx.v3.Head()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond40() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step42() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then41() {
	__ractx._ra394ef510Step42()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If39() {
	if __ractx._ra394ef510Cond40() {
		__ractx._ra394ef510Then41()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond44() bool {
	return __ractx.v9 != __ractx.v5
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step46() {
	__ractx.v0.Fatalf("chain grew: head %d -> %d", __ractx.v5, __ractx.v9)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then45() {
	__ractx._ra394ef510Step46()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If43() {
	if __ractx._ra394ef510Cond44() {
		__ractx._ra394ef510Then45()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510RangeValue48() {
	__ractx.t13 = []string{"state fingerprint changed",
		"not recorded in the command chain", "Why this is dangerous", "Recovery"}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Cond51() bool {
	return !strings.Contains(__ractx.v2.Error(), __ractx.v11)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Step53() {
	__ractx.v0.Fatalf("refusal text is missing %q:\n%s", __ractx.v11, __ractx.v2)
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Then52() {
	__ractx._ra394ef510Step53()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510If50() {
	if __ractx._ra394ef510Cond51() {
		__ractx._ra394ef510Then52()
	}
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Loop49() {
	__ractx._ra394ef510If50()
}
func (__ractx *_ra394ef510Ctx) _ra394ef510Range47() {
	__ractx._ra394ef510RangeValue48()
	for _, __ractx.v11 = range __ractx.t13 {
		if _ra394ef510RunLoop(1, func() {
			__ractx._ra394ef510Loop49()
		}) {
			return
		}
	}
}
func (__ractx *_ra394ef510Ctx) execute() {
	__ractx._ra394ef510Step1()
	__ractx._ra394ef510If2()
	__ractx._ra394ef510Step6()
	__ractx._ra394ef510If7()
	__ractx._ra394ef510If11()
	__ractx._ra394ef510Step16()
	__ractx._ra394ef510If17()
	__ractx._ra394ef510Step21()
	__ractx._ra394ef510If22()
	__ractx._ra394ef510If26()
	__ractx._ra394ef510If30()
	__ractx._ra394ef510If34()
	__ractx._ra394ef510Step38()
	__ractx._ra394ef510If39()
	__ractx._ra394ef510If43()
	__ractx._ra394ef510Range47()
}

var _ra394ef510Return = &struct{}{}
