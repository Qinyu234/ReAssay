package persona

import "fmt"

func (c *Catalog) load(stored storedCatalog) (result1 error) {
	__ractx := &_rac62960dCtx{v0: c, v1: stored}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rac62960dRecoverReturn(value)
	}()
	defer func() {
		_rac62960dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac62960dCtx struct {
	v0     *Catalog
	v1     storedCatalog
	t2     error
	v3     skillRecord
	v4     bool
	v5     []Skill
	v6     int
	v7     Skill
	v8     error
	v9     personaRecord
	v10    bool
	v11    []Persona
	v12    int
	v13    Persona
	v14    error
	defers []func()
	t16    []skillRecord
	t17    []Skill
	t18    []personaRecord
	t19    []Persona
}

func (__ractx *_rac62960dCtx) _rac62960dRangeValue2() {
	__ractx.t16 = __ractx.v1.Skills
}
func (__ractx *_rac62960dCtx) _rac62960dCond5() bool {
	return !validID(__ractx.v3.ID)
}
func (__ractx *_rac62960dCtx) _rac62960dThen6() {
	{
		__ractx.t2 = fmt.Errorf("%w: skill id %q", ErrInvalid, __ractx.v3.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf4() {
	if __ractx._rac62960dCond5() {
		__ractx._rac62960dThen6()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond8() bool {
	return len(__ractx.v3.Revisions) == 0
}
func (__ractx *_rac62960dCtx) _rac62960dThen9() {
	{
		__ractx.t2 = fmt.Errorf("%w: skill %q has no revisions", ErrInvalid, __ractx.v3.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf7() {
	if __ractx._rac62960dCond8() {
		__ractx._rac62960dThen9()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond11() bool {
	return __ractx.v4
}
func (__ractx *_rac62960dCtx) _rac62960dIfInit12() {
	_, __ractx.v4 = __ractx.v0.skills[__ractx.v3.ID]
}
func (__ractx *_rac62960dCtx) _rac62960dThen13() {
	{
		__ractx.t2 = fmt.Errorf("%w: skill %q is duplicated", ErrInvalid, __ractx.v3.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf10() {
	__ractx._rac62960dIfInit12()
	if __ractx._rac62960dCond11() {
		__ractx._rac62960dThen13()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dStep14() {
	__ractx.v5 = make([]Skill, len(__ractx.v3.Revisions))
}
func (__ractx *_rac62960dCtx) _rac62960dRangeValue16() {
	__ractx.t17 = __ractx.v3.Revisions
}
