package bash

import "strings"

type _ra5f0df52dCtx struct {
	v0     Mount
	v1     string
	t2     Layer
	t3     string
	t4     bool
	v5     []string
	v6     string
	v7     string
	defers []func()
	t9     []string
	t10    []string
}

func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond2() bool {
	return !strings.HasPrefix(__ractx.v1, "/")
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen3() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerRoot, "", false
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf1() {
	if __ractx._ra5f0df52dCond2() {
		__ractx._ra5f0df52dThen3()
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond5() bool {
	return __ractx.v1 == "/"
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen6() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerRoot, "", true
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf4() {
	if __ractx._ra5f0df52dCond5() {
		__ractx._ra5f0df52dThen6()
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dStep7() {
	__ractx.v5 = strings.Split(strings.TrimPrefix(__ractx.v1, "/"), "/")
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dRangeValue9() {
	__ractx.t9 = __ractx.v5
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond12() bool {
	return _raAny(func() bool {
		return __ractx.v6 == ""
	}, func() bool {
		return __ractx.v6 == "."
	}, func() bool {
		return __ractx.v6 == ".."
	})
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen13() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerRoot, "", false
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf11() {
	if __ractx._ra5f0df52dCond12() {
		__ractx._ra5f0df52dThen13()
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dLoop10() {
	__ractx._ra5f0df52dIf11()
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dRange8() {
	__ractx._ra5f0df52dRangeValue9()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra5f0df52dRunLoop(1, func() {
			__ractx._ra5f0df52dLoop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond15() bool {
	return len(__ractx.v5) == 1
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond18() bool {
	return __ractx.v5[0] == __ractx.v0.Owner
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen19() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerAccount, "", true
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf17() {
	if __ractx._ra5f0df52dCond18() {
		__ractx._ra5f0df52dThen19()
	}
}
