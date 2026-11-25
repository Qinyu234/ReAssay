package persona

import "errors"

func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then5() {
	__ractx._ra7cdb6079Step6()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If2() {
	__ractx._ra7cdb6079IfInit4()
	if __ractx._ra7cdb6079Cond3() {
		__ractx._ra7cdb6079Then5()
	}
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond8() bool {
	return !errors.Is(__ractx.v3, ErrInvalid)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079IfInit9() {
	_, __ractx.v3 = __ractx.v1.PublishPersona(Persona{ID: "bad",
		Name: "bad", Prompt: "bad.", Skills: []SkillRef{{ID: "explore", Revision: 99}}}, 0)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step11() {
	__ractx.v0.Fatalf("an out-of-range skill revision should return ErrInvalid, got %v", __ractx.v3)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then10() {
	__ractx._ra7cdb6079Step11()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If7() {
	__ractx._ra7cdb6079IfInit9()
	if __ractx._ra7cdb6079Cond8() {
		__ractx._ra7cdb6079Then10()
	}
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond13() bool {
	return !errors.Is(__ractx.v4, ErrNotFound)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079IfInit14() {
	_, __ractx.v4 = __ractx.v1.Persona("bad", 0)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step16() {
	__ractx.v0.Fatalf("a validation failure should not leave a persona behind, got %v", __ractx.v4)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then15() {
	__ractx._ra7cdb6079Step16()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If12() {
	__ractx._ra7cdb6079IfInit14()
	if __ractx._ra7cdb6079Cond13() {
		__ractx._ra7cdb6079Then15()
	}
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step17() {
	__ractx.v5, __ractx.v6 = __ractx.v1.PublishPersona(Persona{ID: "good",
		Name: "good", Prompt: "good.", Skills: []SkillRef{{ID: "explore", Revision: 0}}}, 0)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step21() {
	__ractx.v0.Fatalf("revision=0 should accept the latest skill revision: %v", __ractx.v6)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then20() {
	__ractx._ra7cdb6079Step21()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If18() {
	if __ractx._ra7cdb6079Cond19() {
		__ractx._ra7cdb6079Then20()
	}
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step22() {
	__ractx.v7, __ractx.v6 = __ractx.v1.Resolve("good", 0, nil)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond24() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step26() {
	__ractx.v0.Fatalf("resolve the new persona: %v", __ractx.v6)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then25() {
	__ractx._ra7cdb6079Step26()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If23() {
	if __ractx._ra7cdb6079Cond24() {
		__ractx._ra7cdb6079Then25()
	}
}
