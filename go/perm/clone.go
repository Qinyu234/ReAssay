package perm

func cloneCapability(c Capability) Capability {
	c.kinds = cloneKinds(c.kinds)
	c.opts = cloneAuthOptions(c.opts)
	return c
}
func removeKind(kinds []Kind, remove Kind) (result1 []Kind) {
	__ractx := &_rab9251dfcCtx{v0: kinds, v1: remove}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab9251dfcRecoverReturn(value)
	}()
	defer func() {
		_rab9251dfcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab9251dfcCtx struct {
	v0     []Kind
	v1     Kind
	t2     []Kind
	v3     []Kind
	v4     Kind
	defers []func()
	t6     []Kind
}

func (__ractx *_rab9251dfcCtx) _rab9251dfcCond2() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcThen3() {
	{
		__ractx.t2 = __ractx.v0
		panic(_rab9251dfcReturn)
	}
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcIf1() {
	if __ractx._rab9251dfcCond2() {
		__ractx._rab9251dfcThen3()
	}
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcStep4() {
	__ractx.v3 = make([]Kind, 0, len(__ractx.v0))
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcRangeValue6() {
	__ractx.t6 = __ractx.v0
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcCond9() bool {
	return __ractx.v4 != __ractx.v1
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcStep11() {
	__ractx.v3 = append(__ractx.v3, __ractx.v4)
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcThen10() {
	__ractx._rab9251dfcStep11()
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcIf8() {
	if __ractx._rab9251dfcCond9() {
		__ractx._rab9251dfcThen10()
	}
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcLoop7() {
	__ractx._rab9251dfcIf8()
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcRange5() {
	__ractx._rab9251dfcRangeValue6()
	for _, __ractx.v4 = range __ractx.t6 {
		if _rab9251dfcRunLoop(1, func() {
			__ractx._rab9251dfcLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcCond13() bool {
	return len(__ractx.v3) == 0
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcThen14() {
	{
		__ractx.t2 = nil
		panic(_rab9251dfcReturn)
	}
}
func (__ractx *_rab9251dfcCtx) _rab9251dfcIf12() {
	if __ractx._rab9251dfcCond13() {
		__ractx._rab9251dfcThen14()
	}
}
