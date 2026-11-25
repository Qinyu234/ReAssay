package perm

func normalizeScope(scope Scope) (result1 Scope, result2 error) {
	__ractx := &_rabd7b0036Ctx{v0: scope}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rabd7b0036RecoverReturn(value)
	}()
	defer func() {
		_rabd7b0036RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabd7b0036Ctx struct {
	v0     Scope
	t1     Scope
	t2     error
	v3     string
	v4     error
	v5     string
	v6     string
	v7     string
	defers []func()
}

func (__ractx *_rabd7b0036Ctx) _rabd7b0036Step1() {
	__ractx.v3, __ractx.v4 = normalizeID("workspace", __ractx.v0.WorkspaceID)
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Then4() {
	{
		__ractx.t1, __ractx.t2 = Scope{}, __ractx.v4
		panic(_rabd7b0036Return)
	}
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036If2() {
	if __ractx._rabd7b0036Cond3() {
		__ractx._rabd7b0036Then4()
	}
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Step5() {
	__ractx.v5, __ractx.v4 = normalizeID("session", __ractx.v0.SessionID)
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Then8() {
	{
		__ractx.t1, __ractx.t2 = Scope{}, __ractx.v4
		panic(_rabd7b0036Return)
	}
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036If6() {
	if __ractx._rabd7b0036Cond7() {
		__ractx._rabd7b0036Then8()
	}
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Step9() {
	__ractx.v6, __ractx.v4 = normalizeID("configuration", __ractx.v0.ConfigurationID)
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Then12() {
	{
		__ractx.t1, __ractx.t2 = Scope{}, __ractx.v4
		panic(_rabd7b0036Return)
	}
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036If10() {
	if __ractx._rabd7b0036Cond11() {
		__ractx._rabd7b0036Then12()
	}
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Step13() {
	__ractx.v7, __ractx.v4 = normalizePrefix(__ractx.v0.PathPrefix)
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Cond15() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabd7b0036Ctx) _rabd7b0036Then16() {
	{
		__ractx.t1, __ractx.t2 = Scope{}, __ractx.v4
		panic(_rabd7b0036Return)
	}
}
