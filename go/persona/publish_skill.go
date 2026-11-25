package persona

import "fmt"

func (c *Catalog) PublishSkill(skill Skill, expected int64) (result1 Skill, result2 error) {
	__ractx := &_rab1d27861Ctx{v0: c, v1: skill, v2: expected}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rab1d27861RecoverReturn(value)
	}()
	defer func() {
		_rab1d27861RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab1d27861Ctx struct {
	v0     *Catalog
	v1     Skill
	v2     int64
	t3     Skill
	t4     error
	v5     error
	v6     []Skill
	v7     Skill
	v8     error
	v9     Skill
	v10    error
	defers []func()
}

func (__ractx *_rab1d27861Ctx) _rab1d27861Cond2() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rab1d27861Ctx) _rab1d27861IfInit3() {
	__ractx.v5 = validateSkill(__ractx.v1)
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then4() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, __ractx.v5
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If1() {
	__ractx._rab1d27861IfInit3()
	if __ractx._rab1d27861Cond2() {
		__ractx._rab1d27861Then4()
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Cond6() bool {
	return __ractx.v2 < 0
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then7() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, fmt.Errorf("%w: expected must not be negative", ErrInvalid)
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If5() {
	if __ractx._rab1d27861Cond6() {
		__ractx._rab1d27861Then7()
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step8() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step9() {
	__ractx.v6 = __ractx.v0.skills[__ractx.v1.ID]
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Cond11() bool {
	return __ractx.v2 == 0
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Cond14() bool {
	return len(__ractx.v6) > 0
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Then15() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, fmt.Errorf("%w: skill %q already exists", ErrConflict, __ractx.v1.ID)
		panic(_rab1d27861Return)
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861If13() {
	if __ractx._rab1d27861Cond14() {
		__ractx._rab1d27861Then15()
	}
}
func (__ractx *_rab1d27861Ctx) _rab1d27861Step16() {
	__ractx.v7 = cloneSkill(__ractx.v1)
	__ractx.v7.Revision = 1
	__ractx.v0.skills[__ractx.v1.ID] = []Skill{__ractx.v7}
}
