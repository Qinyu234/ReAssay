package auth

func _raf4f10607All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf4f10607Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}
func equalStrings(a, b []string) (result1 bool) {
	__ractx := &_ra8e99724dCtx{v0: a, v1: b}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra8e99724dRecoverReturn(value)
	}()
	defer func() {
		_ra8e99724dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8e99724dCtx struct {
	v0     []string
	v1     []string
	t2     bool
	v3     int
	defers []func()
	t5     []string
}

func (__ractx *_ra8e99724dCtx) _ra8e99724dCond2() bool {
	return len(__ractx.v0) != len(__ractx.v1)
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dThen3() {
	{
		__ractx.t2 = false
		panic(_ra8e99724dReturn)
	}
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dIf1() {
	if __ractx._ra8e99724dCond2() {
		__ractx._ra8e99724dThen3()
	}
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dRangeValue5() {
	__ractx.t5 = __ractx.v0
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dCond8() bool {
	return __ractx.v0[__ractx.v3] != __ractx.v1[__ractx.v3]
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dThen9() {
	{
		__ractx.t2 = false
		panic(_ra8e99724dReturn)
	}
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dIf7() {
	if __ractx._ra8e99724dCond8() {
		__ractx._ra8e99724dThen9()
	}
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dLoop6() {
	__ractx._ra8e99724dIf7()
}
func (__ractx *_ra8e99724dCtx) _ra8e99724dRange4() {
	__ractx._ra8e99724dRangeValue5()
	for __ractx.v3 = range __ractx.t5 {
		if _ra8e99724dRunLoop(1, func() {
			__ractx._ra8e99724dLoop6()
		}) {
			return
		}
	}
}
