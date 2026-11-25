package persona

import "errors"

func (__ractx *_ra65052e54Ctx) _ra65052e54Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step11() {
	__ractx.v0.Fatalf("publish new persona: %v", __ractx.v4)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Then10() {
	__ractx._ra65052e54Step11()
}
func (__ractx *_ra65052e54Ctx) _ra65052e54If8() {
	if __ractx._ra65052e54Cond9() {
		__ractx._ra65052e54Then10()
	}
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Cond13() bool {
	return !errors.Is(__ractx.v6, ErrNotFound)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54IfInit14() {
	_, __ractx.v6 = __ractx.v1.Persona("fresh", 0)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step16() {
	__ractx.v0.Fatalf("the new persona should not be visible before reload, got %v", __ractx.v6)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Then15() {
	__ractx._ra65052e54Step16()
}
func (__ractx *_ra65052e54Ctx) _ra65052e54If12() {
	__ractx._ra65052e54IfInit14()
	if __ractx._ra65052e54Cond13() {
		__ractx._ra65052e54Then15()
	}
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Cond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra65052e54Ctx) _ra65052e54IfInit19() {
	__ractx.v7 = __ractx.v1.Reload()
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step21() {
	__ractx.v0.Fatalf("reload: %v", __ractx.v7)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Then20() {
	__ractx._ra65052e54Step21()
}
func (__ractx *_ra65052e54Ctx) _ra65052e54If17() {
	__ractx._ra65052e54IfInit19()
	if __ractx._ra65052e54Cond18() {
		__ractx._ra65052e54Then20()
	}
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step22() {
	__ractx.v8, __ractx.v4 = __ractx.v1.Persona("fresh", 0)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Cond24() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step26() {
	__ractx.v0.Fatalf("cannot read the new persona after reload: %v", __ractx.v4)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Then25() {
	__ractx._ra65052e54Step26()
}
func (__ractx *_ra65052e54Ctx) _ra65052e54If23() {
	if __ractx._ra65052e54Cond24() {
		__ractx._ra65052e54Then25()
	}
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Cond28() bool {
	return __ractx.v8.Revision != __ractx.v5.Revision || __ractx.v8.Prompt != "new hint"
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Step30() {
	__ractx.v0.Fatalf("persona after reload = %+v, want %+v", __ractx.v8, __ractx.v5)
}
func (__ractx *_ra65052e54Ctx) _ra65052e54Then29() {
	__ractx._ra65052e54Step30()
}
