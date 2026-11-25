package persona

import "errors"

func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond28() bool {
	return len(__ractx.v7.Skills) != 1 || __ractx.v7.Skills[0].ID != "explore"
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step30() {
	__ractx.v0.Fatalf("resolved skills = %+v", __ractx.v7.Skills)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then29() {
	__ractx._ra7cdb6079Step30()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If27() {
	if __ractx._ra7cdb6079Cond28() {
		__ractx._ra7cdb6079Then29()
	}
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step31() {
	__ractx.v8, __ractx.v6 = __ractx.v1.PublishPersona(Persona{ID: "good",
		Name: "good", Prompt: "good two."}, __ractx.v5.Revision)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond33() bool {
	return __ractx.v6 != nil || __ractx.v8.Revision != 2
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step35() {
	__ractx.v0.Fatalf("update persona = %+v, %v", __ractx.v8, __ractx.v6)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then34() {
	__ractx._ra7cdb6079Step35()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If32() {
	if __ractx._ra7cdb6079Cond33() {
		__ractx._ra7cdb6079Then34()
	}
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Cond37() bool {
	return !errors.Is(__ractx.v9, ErrInvalid)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079IfInit38() {
	_, __ractx.v9 = __ractx.v1.PublishPersona(Persona{ID: "good",
		Name: "good", Prompt: "good three.", Skills: []SkillRef{{ID: "explore", Revision: 99}}}, 2)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Step40() {
	__ractx.v0.Fatalf("an out-of-range skill revision on update should return ErrInvalid, got %v", __ractx.v9)
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079Then39() {
	__ractx._ra7cdb6079Step40()
}
func (__ractx *_ra7cdb6079Ctx) _ra7cdb6079If36() {
	__ractx._ra7cdb6079IfInit38()
	if __ractx._ra7cdb6079Cond37() {
		__ractx._ra7cdb6079Then39()
	}
}
func (__ractx *_ra7cdb6079Ctx) execute() {
	__ractx._ra7cdb6079Step1()
	__ractx._ra7cdb6079If2()
	__ractx._ra7cdb6079If7()
	__ractx._ra7cdb6079If12()
	__ractx._ra7cdb6079Step17()
	__ractx._ra7cdb6079If18()
	__ractx._ra7cdb6079Step22()
	__ractx._ra7cdb6079If23()
	__ractx._ra7cdb6079If27()
	__ractx._ra7cdb6079Step31()
	__ractx._ra7cdb6079If32()
	__ractx._ra7cdb6079If36()
}

var _ra7cdb6079Return = &struct{}{}

type _ra7cdb6079Loop struct {
	id        int
	breakLoop bool
}

func _ra7cdb6079RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7cdb6079RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7cdb6079Return {
		panic(value)
	}
}
