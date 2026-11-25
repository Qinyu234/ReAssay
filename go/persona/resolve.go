package persona

func (c *Catalog) Resolve(personaID string, revision int64, extra []SkillRef) (result1 Resolved, result2 error) {
	__ractx := &_ra8e45952bCtx{v0: c, v1: personaID, v2: revision, v3: extra}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra8e45952bRecoverReturn(value)
	}()
	defer func() {
		_ra8e45952bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8e45952bCtx struct {
	v0     *Catalog
	v1     string
	v2     int64
	v3     []SkillRef
	t4     Resolved
	t5     error
	v6     Persona
	v7     error
	v8     []SkillRef
	v9     Resolved
	v10    map[string]bool
	v11    map[string]bool
	v12    SkillRef
	v13    Skill
	v14    error
	v15    string
	defers []func()
	t17    []SkillRef
	t18    []string
}

func (__ractx *_ra8e45952bCtx) _ra8e45952bStep1() {
	__ractx.v0.mu.RLock()
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep2() {
	__ractx.v6, __ractx.v7 = __ractx.v0.personaLocked(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bCond4() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bThen5() {
	{
		__ractx.t4, __ractx.t5 = Resolved{}, __ractx.v7
		panic(_ra8e45952bReturn)
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bIf3() {
	if __ractx._ra8e45952bCond4() {
		__ractx._ra8e45952bThen5()
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep6() {
	__ractx.v8 = make([]SkillRef, 0, len(__ractx.v6.Skills)+len(__ractx.v3))
	__ractx.v8 = append(__ractx.v8, __ractx.v6.Skills...)
	__ractx.v8 = append(__ractx.v8, __ractx.v3...)
	__ractx.v9 = Resolved{PersonaID: __ractx.v6.ID, PersonaRevision: __ractx.v6.Revision, Prompt: __ractx.v6.Prompt}
	__ractx.v10 = make(map[string]bool)
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep7() {
	__ractx.v11 = make(map[string]bool)
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bRangeValue9() {
	__ractx.t17 = __ractx.v8
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bCond12() bool {
	return __ractx.v10[__ractx.v12.ID]
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bThen13() {
	panic(_ra8e45952bLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bIf11() {
	if __ractx._ra8e45952bCond12() {
		__ractx._ra8e45952bThen13()
	}
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bStep14() {
	__ractx.v10[__ractx.v12.ID] = true
	__ractx.v13, __ractx.v14 = __ractx.v0.skillLocked(__ractx.v12.ID, __ractx.v12.Revision)
}
func (__ractx *_ra8e45952bCtx) _ra8e45952bCond16() bool {
	return __ractx.v14 != nil
}
