package bash

import "reassay/world"

func (__ractx *_raf8168132Ctx) _raf8168132Then7() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, __ractx.v8
		panic(_raf8168132Return)
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132If5() {
	if __ractx._raf8168132Cond6() {
		__ractx._raf8168132Then7()
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132Step8() {
	__ractx.v9, __ractx.v8 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_raf8168132Ctx) _raf8168132Cond10() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raf8168132Ctx) _raf8168132Then11() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, __ractx.v8
		panic(_raf8168132Return)
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132If9() {
	if __ractx._raf8168132Cond10() {
		__ractx._raf8168132Then11()
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132Step12() {
	__ractx.v10, __ractx.v8 = world.ParseDoc(__ractx.v9)
}
func (__ractx *_raf8168132Ctx) _raf8168132Cond14() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raf8168132Ctx) _raf8168132Then15() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, __ractx.v8
		panic(_raf8168132Return)
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132If13() {
	if __ractx._raf8168132Cond14() {
		__ractx._raf8168132Then15()
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132RangeValue17() {
	__ractx.t16 = sedCommands(__ractx.v10, __ractx.v1, __ractx.v7)
}
func (__ractx *_raf8168132Ctx) _raf8168132Step19() {
	__ractx.v12, __ractx.v13 = applyPair(__ractx.v0, __ractx.v11)
}
func (__ractx *_raf8168132Ctx) _raf8168132Cond21() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf8168132Ctx) _raf8168132Then22() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, __ractx.v13
		panic(_raf8168132Return)
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132If20() {
	if __ractx._raf8168132Cond21() {
		__ractx._raf8168132Then22()
	}
}
func (__ractx *_raf8168132Ctx) _raf8168132Step23() {
	__ractx.v5 = append(__ractx.v5, __ractx.v12)
}
func (__ractx *_raf8168132Ctx) _raf8168132Loop18() {
	__ractx._raf8168132Step19()
	__ractx._raf8168132If20()
	__ractx._raf8168132Step23()
}
func (__ractx *_raf8168132Ctx) _raf8168132Range16() {
	__ractx._raf8168132RangeValue17()
	for _, __ractx.v11 = range __ractx.t16 {
		if _raf8168132RunLoop(2, func() {
			__ractx._raf8168132Loop18()
		}) {
			return
		}
	}
}
