package persona

import "fmt"

func (__ractx *_raddbb36ceCtx) _raddbb36ceThen18() {
	{
		__ractx.t3, __ractx.t4 = Persona{},
			fmt.Errorf("%w: persona %q references skill %q revision %d, latest is %d",
				ErrInvalid, __ractx.v1.ID, __ractx.v6.ID, __ractx.v6.Revision, len(__ractx.v7))
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf16() {
	if __ractx._raddbb36ceCond17() {
		__ractx._raddbb36ceThen18()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceLoop11() {
	__ractx._raddbb36ceStep12()
	__ractx._raddbb36ceIf13()
	__ractx._raddbb36ceIf16()
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceRange9() {
	__ractx._raddbb36ceRangeValue10()
	for _, __ractx.v6 = range __ractx.t15 {
		if _raddbb36ceRunLoop(1, func() {
			__ractx._raddbb36ceLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep19() {
	__ractx.v9 = __ractx.v0.personas[__ractx.v1.ID]
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond21() bool {
	return __ractx.v2 == 0
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond24() bool {
	return len(__ractx.v9) > 0
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen25() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, fmt.Errorf("%w: persona %q already exists", ErrConflict, __ractx.v1.ID)
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf23() {
	if __ractx._raddbb36ceCond24() {
		__ractx._raddbb36ceThen25()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep26() {
	__ractx.v10 = clonePersona(__ractx.v1)
	__ractx.v10.Revision = 1
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep27() {
	__ractx.v0.personas[__ractx.v1.ID] = []Persona{__ractx.v10}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond29() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIfInit30() {
	__ractx.v11 = __ractx.v0.saveLocked()
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep32() {
	delete(__ractx.v0.personas, __ractx.v1.ID)
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen31() {
	__ractx._raddbb36ceStep32()
	{
		__ractx.t3, __ractx.t4 = Persona{}, __ractx.v11
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf28() {
	__ractx._raddbb36ceIfInit30()
	if __ractx._raddbb36ceCond29() {
		__ractx._raddbb36ceThen31()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen22() {
	__ractx._raddbb36ceIf23()
	__ractx._raddbb36ceStep26()
	__ractx._raddbb36ceStep27()
	__ractx._raddbb36ceIf28()
	{
		__ractx.t3, __ractx.t4 = clonePersona(__ractx.v10), nil
		panic(_raddbb36ceReturn)
	}
}
