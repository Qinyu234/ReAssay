package bash

func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIfInit5() {
	__ractx.v3 = __ractx.v1.CreateDir("a")
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep7() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen6() {
	__ractx._ra8e25f30bStep7()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf3() {
	__ractx._ra8e25f30bIfInit5()
	if __ractx._ra8e25f30bCond4() {
		__ractx._ra8e25f30bThen6()
	}
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIfInit10() {
	__ractx.v4 = __ractx.v1.CreateDir("a/b")
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep12() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen11() {
	__ractx._ra8e25f30bStep12()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf8() {
	__ractx._ra8e25f30bIfInit10()
	if __ractx._ra8e25f30bCond9() {
		__ractx._ra8e25f30bThen11()
	}
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIfInit15() {
	__ractx.v5 = __ractx.v1.CreateDir("a/b/c")
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep17() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen16() {
	__ractx._ra8e25f30bStep17()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf13() {
	__ractx._ra8e25f30bIfInit15()
	if __ractx._ra8e25f30bCond14() {
		__ractx._ra8e25f30bThen16()
	}
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep18() {
	_, __ractx.v6, _, __ractx.v7 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "cd a/b/c ; cd ../../..")
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond20() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep22() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bThen21() {
	__ractx._ra8e25f30bStep22()
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bIf19() {
	if __ractx._ra8e25f30bCond20() {
		__ractx._ra8e25f30bThen21()
	}
}
func (__ractx *_ra8e25f30bCtx) _ra8e25f30bCond24() bool {
	return __ractx.v6 != __ractx.v2.Path()
}
