package persona

import "fmt"

func (c *Catalog) PublishPersona(value Persona, expected int64) (result1 Persona, result2 error) {
	__ractx := &_raddbb36ceCtx{v0: c, v1: value, v2: expected}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_raddbb36ceRecoverReturn(value)
	}()
	defer func() {
		_raddbb36ceRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raddbb36ceCtx struct {
	v0     *Catalog
	v1     Persona
	v2     int64
	t3     Persona
	t4     error
	v5     error
	v6     SkillRef
	v7     []Skill
	v8     bool
	v9     []Persona
	v10    Persona
	v11    error
	v12    Persona
	v13    error
	defers []func()
	t15    []SkillRef
}

func (__ractx *_raddbb36ceCtx) _raddbb36ceCond2() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIfInit3() {
	__ractx.v5 = validatePersona(__ractx.v1)
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen4() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, __ractx.v5
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf1() {
	__ractx._raddbb36ceIfInit3()
	if __ractx._raddbb36ceCond2() {
		__ractx._raddbb36ceThen4()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond6() bool {
	return __ractx.v2 < 0
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen7() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, fmt.Errorf("%w: expected must not be negative", ErrInvalid)
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf5() {
	if __ractx._raddbb36ceCond6() {
		__ractx._raddbb36ceThen7()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep8() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceRangeValue10() {
	__ractx.t15 = __ractx.v1.Skills
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep12() {
	__ractx.v7, __ractx.v8 = __ractx.v0.skills[__ractx.v6.ID]
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond14() bool {
	return !__ractx.v8 || len(__ractx.v7) == 0
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen15() {
	{
		__ractx.t3, __ractx.t4 = Persona{},
			fmt.Errorf("%w: persona %q references unknown skill %q", ErrInvalid, __ractx.v1.ID, __ractx.v6.ID)
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf13() {
	if __ractx._raddbb36ceCond14() {
		__ractx._raddbb36ceThen15()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond17() bool {
	return __ractx.v6.Revision > int64(len(__ractx.v7))
}
