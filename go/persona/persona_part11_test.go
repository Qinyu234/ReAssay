package persona

func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6IfInit15() {
	_, __ractx.v5 = __ractx.v1.PublishSkill(__ractx.v4, 0)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step17() {
	__ractx.v0.Fatalf("create beta: %v", __ractx.v5)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then16() {
	__ractx._ra983c2bb6Step17()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If13() {
	__ractx._ra983c2bb6IfInit15()
	if __ractx._ra983c2bb6Cond14() {
		__ractx._ra983c2bb6Then16()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step18() {
	__ractx.v6 = Persona{ID: "custom", Name: "Custom",
		Description: "Test", Prompt: "hint", Skills: []SkillRef{{ID: "alpha", Revision: 1}, {ID: "beta", Revision: 0}}}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond20() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6IfInit21() {
	_, __ractx.v7 = __ractx.v1.PublishPersona(__ractx.v6, 0)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step23() {
	__ractx.v0.Fatalf("create persona: %v", __ractx.v7)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then22() {
	__ractx._ra983c2bb6Step23()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If19() {
	__ractx._ra983c2bb6IfInit21()
	if __ractx._ra983c2bb6Cond20() {
		__ractx._ra983c2bb6Then22()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step24() {
	__ractx.v8, __ractx.v9 = __ractx.v1.Resolve("custom", 0,
		[]SkillRef{{ID: "beta", Revision: 1}, {ID: "alpha", Revision: 1}})
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond26() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step28() {
	__ractx.v0.Fatalf("resolve: %v", __ractx.v9)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then27() {
	__ractx._ra983c2bb6Step28()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If25() {
	if __ractx._ra983c2bb6Cond26() {
		__ractx._ra983c2bb6Then27()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond30() bool {
	return _raAny(func() bool {
		return __ractx.v8.PersonaID != "custom"
	}, func() bool {
		return __ractx.v8.PersonaRevision != 1
	}, func() bool {
		return __ractx.v8.Prompt != "hint"
	})
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step32() {
	__ractx.v0.Fatalf("persona info = %+v", __ractx.v8)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then31() {
	__ractx._ra983c2bb6Step32()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If29() {
	if __ractx._ra983c2bb6Cond30() {
		__ractx._ra983c2bb6Then31()
	}
}
