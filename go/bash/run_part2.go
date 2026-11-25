package bash

import (
	"errors"
	"reassay/world"
)

func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then12() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v11
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If10() {
	if __ractx._ra4e35c500Cond11() {
		__ractx._ra4e35c500Then12()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond14() bool {
	return len(__ractx.v14) != 0
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then15() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, errors.New("redirect needs a stdout command")
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If13() {
	if __ractx._ra4e35c500Cond14() {
		__ractx._ra4e35c500Then15()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond17() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500IfInit18() {
	__ractx.v15 = checkRedirectParent(__ractx.v0, __ractx.v10, __ractx.v7)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then19() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v15
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If16() {
	__ractx._ra4e35c500IfInit18()
	if __ractx._ra4e35c500Cond17() {
		__ractx._ra4e35c500Then19()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Step20() {
	__ractx.v16, __ractx.v11 = writePair(__ractx.v0, __ractx.v10, []byte(__ractx.v13), __ractx.v1.appendTo)
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond22() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then23() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", nil, __ractx.v11
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If21() {
	if __ractx._ra4e35c500Cond22() {
		__ractx._ra4e35c500Then23()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then4() {
	__ractx._ra4e35c500Step5()
	__ractx._ra4e35c500If6()
	__ractx._ra4e35c500Step9()
	__ractx._ra4e35c500If10()
	__ractx._ra4e35c500If13()
	__ractx._ra4e35c500If16()
	__ractx._ra4e35c500Step20()
	__ractx._ra4e35c500If21()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = "", []world.Pair{__ractx.v16}, nil
		panic(_ra4e35c500Return)
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500If2() {
	if __ractx._ra4e35c500Cond3() {
		__ractx._ra4e35c500Then4()
	}
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Cond25() bool {
	return __ractx.v1.kind == stepLs
}
func (__ractx *_ra4e35c500Ctx) _ra4e35c500Then26() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = lsStepMounted(__ractx.v0, __ractx.v1, __ractx.v2, __ractx.v3, __ractx.v8)
		panic(_ra4e35c500Return)
	}
}
