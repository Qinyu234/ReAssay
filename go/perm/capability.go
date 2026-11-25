package perm

import "fmt"

func (c Capability) Scope() Scope {
	return c.scope
}
func (c Capability) Kinds() []Kind {
	return cloneKinds(c.kinds)
}
func (c Capability) Delegate() bool {
	return c.delegate
}
func (c Capability) Narrow(childSession string, delegate bool) (result1 Capability, result2 error) {
	__ractx := &_ra29f5499dCtx{v0: c, v1: childSession, v2: delegate}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra29f5499dRecoverReturn(value)
	}()
	defer func() {
		_ra29f5499dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra29f5499dCtx struct {
	v0     Capability
	v1     string
	v2     bool
	t3     Capability
	t4     error
	v5     string
	v6     error
	v7     Capability
	defers []func()
}

func (__ractx *_ra29f5499dCtx) _ra29f5499dStep1() {
	__ractx.v5, __ractx.v6 = normalizeID("session", __ractx.v1)
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dCond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dThen4() {
	{
		__ractx.t3, __ractx.t4 = Capability{}, __ractx.v6
		panic(_ra29f5499dReturn)
	}
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dIf2() {
	if __ractx._ra29f5499dCond3() {
		__ractx._ra29f5499dThen4()
	}
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dCond6() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dThen7() {
	{
		__ractx.t3, __ractx.t4 = Capability{},
			fmt.Errorf("permission escalation: a child session id is required; the p"+"arent session scope is %q",
				__ractx.v0.scope.SessionID)
		panic(_ra29f5499dReturn)
	}
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dIf5() {
	if __ractx._ra29f5499dCond6() {
		__ractx._ra29f5499dThen7()
	}
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dCond9() bool {
	return __ractx.v2 && !__ractx.v0.delegate
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dThen10() {
	{
		__ractx.t3, __ractx.t4 = Capability{},
			fmt.Errorf("permission escalation: the parent capability is not delegabl"+"e, so the child cannot add delegate")
		panic(_ra29f5499dReturn)
	}
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dIf8() {
	if __ractx._ra29f5499dCond9() {
		__ractx._ra29f5499dThen10()
	}
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dStep11() {
	__ractx.v7 = cloneCapability(__ractx.v0)
	__ractx.v7.scope.SessionID = __ractx.v5
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dCond13() bool {
	return !__ractx.v2
}
func (__ractx *_ra29f5499dCtx) _ra29f5499dStep15() {
	__ractx.v7.delegate = false
	__ractx.v7.kinds = removeKind(__ractx.v7.kinds, KindDelegate)
}
