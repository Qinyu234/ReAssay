package persona

import "fmt"

func (__ractx *_rac62960dCtx) _rac62960dCond19() bool {
	return __ractx.v7.ID != __ractx.v3.ID
}
func (__ractx *_rac62960dCtx) _rac62960dThen20() {
	{
		__ractx.t2 = fmt.Errorf("%w: skill record %q contains %q", ErrInvalid, __ractx.v3.ID, __ractx.v7.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf18() {
	if __ractx._rac62960dCond19() {
		__ractx._rac62960dThen20()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond22() bool {
	return __ractx.v7.Revision != int64(__ractx.v6+1)
}
func (__ractx *_rac62960dCtx) _rac62960dThen23() {
	{
		__ractx.t2 = fmt.Errorf("%w: revisions for skill %q are not contiguous", ErrInvalid, __ractx.v3.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf21() {
	if __ractx._rac62960dCond22() {
		__ractx._rac62960dThen23()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond25() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rac62960dCtx) _rac62960dIfInit26() {
	__ractx.v8 = validateSkill(__ractx.v7)
}
func (__ractx *_rac62960dCtx) _rac62960dThen27() {
	{
		__ractx.t2 = __ractx.v8
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf24() {
	__ractx._rac62960dIfInit26()
	if __ractx._rac62960dCond25() {
		__ractx._rac62960dThen27()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dStep28() {
	__ractx.v5[__ractx.v6] = cloneSkill(__ractx.v7)
}
func (__ractx *_rac62960dCtx) _rac62960dLoop17() {
	__ractx._rac62960dIf18()
	__ractx._rac62960dIf21()
	__ractx._rac62960dIf24()
	__ractx._rac62960dStep28()
}
func (__ractx *_rac62960dCtx) _rac62960dRange15() {
	__ractx._rac62960dRangeValue16()
	for __ractx.v6, __ractx.v7 = range __ractx.t17 {
		if _rac62960dRunLoop(2, func() {
			__ractx._rac62960dLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_rac62960dCtx) _rac62960dStep29() {
	__ractx.v0.skills[__ractx.v3.ID] = __ractx.v5
}
func (__ractx *_rac62960dCtx) _rac62960dLoop3() {
	__ractx._rac62960dIf4()
	__ractx._rac62960dIf7()
	__ractx._rac62960dIf10()
	__ractx._rac62960dStep14()
	__ractx._rac62960dRange15()
	__ractx._rac62960dStep29()
}
func (__ractx *_rac62960dCtx) _rac62960dRange1() {
	__ractx._rac62960dRangeValue2()
	for _, __ractx.v3 = range __ractx.t16 {
		if _rac62960dRunLoop(1, func() {
			__ractx._rac62960dLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_rac62960dCtx) _rac62960dRangeValue31() {
	__ractx.t18 = __ractx.v1.Personas
}
