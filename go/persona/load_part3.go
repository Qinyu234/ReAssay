package persona

import "fmt"

func (__ractx *_rac62960dCtx) _rac62960dCond34() bool {
	return !validID(__ractx.v9.ID)
}
func (__ractx *_rac62960dCtx) _rac62960dThen35() {
	{
		__ractx.t2 = fmt.Errorf("%w: persona id %q", ErrInvalid, __ractx.v9.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf33() {
	if __ractx._rac62960dCond34() {
		__ractx._rac62960dThen35()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond37() bool {
	return len(__ractx.v9.Revisions) == 0
}
func (__ractx *_rac62960dCtx) _rac62960dThen38() {
	{
		__ractx.t2 = fmt.Errorf("%w: persona %q has no revisions", ErrInvalid, __ractx.v9.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf36() {
	if __ractx._rac62960dCond37() {
		__ractx._rac62960dThen38()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond40() bool {
	return __ractx.v10
}
func (__ractx *_rac62960dCtx) _rac62960dIfInit41() {
	_, __ractx.v10 = __ractx.v0.personas[__ractx.v9.ID]
}
func (__ractx *_rac62960dCtx) _rac62960dThen42() {
	{
		__ractx.t2 = fmt.Errorf("%w: persona %q is duplicated", ErrInvalid, __ractx.v9.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf39() {
	__ractx._rac62960dIfInit41()
	if __ractx._rac62960dCond40() {
		__ractx._rac62960dThen42()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dStep43() {
	__ractx.v11 = make([]Persona, len(__ractx.v9.Revisions))
}
func (__ractx *_rac62960dCtx) _rac62960dRangeValue45() {
	__ractx.t19 = __ractx.v9.Revisions
}
func (__ractx *_rac62960dCtx) _rac62960dCond48() bool {
	return __ractx.v13.ID != __ractx.v9.ID
}
func (__ractx *_rac62960dCtx) _rac62960dThen49() {
	{
		__ractx.t2 = fmt.Errorf("%w: persona record %q contains %q", ErrInvalid, __ractx.v9.ID, __ractx.v13.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf47() {
	if __ractx._rac62960dCond48() {
		__ractx._rac62960dThen49()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond51() bool {
	return __ractx.v13.Revision != int64(__ractx.v12+1)
}
func (__ractx *_rac62960dCtx) _rac62960dThen52() {
	{
		__ractx.t2 = fmt.Errorf("%w: revisions for persona %q are not contiguous", ErrInvalid, __ractx.v9.ID)
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf50() {
	if __ractx._rac62960dCond51() {
		__ractx._rac62960dThen52()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dCond54() bool {
	return __ractx.v14 != nil
}
func (__ractx *_rac62960dCtx) _rac62960dIfInit55() {
	__ractx.v14 = validatePersona(__ractx.v13)
}
