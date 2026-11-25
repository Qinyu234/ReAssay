package executor

import "reassay/perm"

func planToolCall(capability perm.Capability, sessionID string, call Call) (result1 Operation) {
	__ractx := &_racede043fCtx{v0: capability, v1: sessionID, v2: call}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_racede043fRecoverReturn(value)
	}()
	defer func() {
		_racede043fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racede043fCtx struct {
	v0     perm.Capability
	v1     string
	v2     Call
	t3     Operation
	v4     Operation
	v5     perm.Scope
	v6     error
	defers []func()
	t8     string
}

func (__ractx *_racede043fCtx) _racede043fStep1() {
	__ractx.v4 = Operation{ID: __ractx.v2.ID, Tool: __ractx.v2.Name}
	__ractx.v5 = operationScope(__ractx.v0, __ractx.v1)
}
func (__ractx *_racede043fCtx) _racede043fCase3() bool {
	return __ractx.t8 == "read"
}
func (__ractx *_racede043fCtx) _racede043fCaseBody4() {
	{
		__ractx.t3 = planPathCall(&__ractx.v4, __ractx.v0, __ractx.v2, false)
		panic(_racede043fReturn)
	}
}
func (__ractx *_racede043fCtx) _racede043fCase5() bool {
	return _racede043fAny(func() bool {
		return __ractx.t8 == "write"
	}, func() bool {
		return __ractx.t8 == "edit"
	})
}
func (__ractx *_racede043fCtx) _racede043fCaseBody6() {
	{
		__ractx.t3 = planPathCall(&__ractx.v4, __ractx.v0, __ractx.v2, true)
		panic(_racede043fReturn)
	}
}
func (__ractx *_racede043fCtx) _racede043fCase7() bool {
	return __ractx.t8 == "bash"
}
func (__ractx *_racede043fCtx) _racede043fCaseBody8() {
	{
		__ractx.t3 = planBashCall(&__ractx.v4, __ractx.v0, __ractx.v5, __ractx.v2)
		panic(_racede043fReturn)
	}
}
func (__ractx *_racede043fCtx) _racede043fCase9() bool {
	return __ractx.t8 == "todo"
}
func (__ractx *_racede043fCtx) _racede043fStep11() {
	__ractx.v4.Kind = string(perm.KindConfigure)
	__ractx.v4.Reversibility = classReversible
}
func (__ractx *_racede043fCtx) _racede043fCond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racede043fCtx) _racede043fIfInit14() {
	__ractx.v6 = __ractx.v0.Allows(perm.KindConfigure, __ractx.v5)
}
func (__ractx *_racede043fCtx) _racede043fThen15() {
	{
		__ractx.t3 = denyOperation(__ractx.v4, __ractx.v6.Error())
		panic(_racede043fReturn)
	}
}
func (__ractx *_racede043fCtx) _racede043fIf12() {
	__ractx._racede043fIfInit14()
	if __ractx._racede043fCond13() {
		__ractx._racede043fThen15()
	}
}
