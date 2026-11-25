package perm

import "reassay/auth"

func Grant(opts Options) (result1 Capability, result2 error) {
	__ractx := &_ra5c6556ffCtx{v0: opts}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra5c6556ffRecoverReturn(value)
	}()
	defer func() {
		_ra5c6556ffRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5c6556ffCtx struct {
	v0     Options
	t1     Capability
	t2     error
	v3     Scope
	v4     error
	v5     []Kind
	v6     bool
	v7     auth.Rights
	defers []func()
}

func (__ractx *_ra5c6556ffCtx) _ra5c6556ffStep1() {
	__ractx.v3, __ractx.v4 = normalizeScope(__ractx.v0.Scope)
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffThen4() {
	{
		__ractx.t1, __ractx.t2 = Capability{}, __ractx.v4
		panic(_ra5c6556ffReturn)
	}
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffIf2() {
	if __ractx._ra5c6556ffCond3() {
		__ractx._ra5c6556ffThen4()
	}
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffStep5() {
	__ractx.v5, __ractx.v6, __ractx.v4 = normalizeKinds(__ractx.v0.Kinds, __ractx.v0.Delegate)
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffThen8() {
	{
		__ractx.t1, __ractx.t2 = Capability{}, __ractx.v4
		panic(_ra5c6556ffReturn)
	}
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffIf6() {
	if __ractx._ra5c6556ffCond7() {
		__ractx._ra5c6556ffThen8()
	}
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffStep9() {
	__ractx.v7, __ractx.v4 = auth.Grant(__ractx.v0.Options)
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffCond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffThen12() {
	{
		__ractx.t1, __ractx.t2 = Capability{}, __ractx.v4
		panic(_ra5c6556ffReturn)
	}
}
func (__ractx *_ra5c6556ffCtx) _ra5c6556ffIf10() {
	if __ractx._ra5c6556ffCond11() {
		__ractx._ra5c6556ffThen12()
	}
}
func (__ractx *_ra5c6556ffCtx) execute() {
	__ractx._ra5c6556ffStep1()
	__ractx._ra5c6556ffIf2()
	__ractx._ra5c6556ffStep5()
	__ractx._ra5c6556ffIf6()
	__ractx._ra5c6556ffStep9()
	__ractx._ra5c6556ffIf10()
	{
		__ractx.t1, __ractx.t2 = Capability{scope: __ractx.v3,
			kinds: __ractx.v5, delegate: __ractx.v6, rights: __ractx.v7, opts: cloneAuthOptions(__ractx.v0.Options)}, nil
		panic(_ra5c6556ffReturn)
	}
}
