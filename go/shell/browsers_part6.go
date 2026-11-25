package shell

import (
	"os/exec"
	"runtime"
)

func (__ractx *_ra1ab17906Ctx) _ra1ab17906If4() {
	__ractx._ra1ab17906IfInit6()
	if __ractx._ra1ab17906Cond5() {
		__ractx._ra1ab17906Then7()
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906CaseBody3() {
	__ractx._ra1ab17906If4()
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Case8() bool {
	return __ractx.t12 == "darwin"
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Cond11() bool {
	return __ractx.v8 == nil
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906IfInit12() {
	__ractx.v7, __ractx.v8 = exec.LookPath("open")
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Then13() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4 = __ractx.v7, "open", []string{__ractx.v0}, true
		panic(_ra1ab17906Return)
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906If10() {
	__ractx._ra1ab17906IfInit12()
	if __ractx._ra1ab17906Cond11() {
		__ractx._ra1ab17906Then13()
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906CaseBody9() {
	__ractx._ra1ab17906If10()
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Cond16() bool {
	return __ractx.v10 == nil
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906IfInit17() {
	__ractx.v9, __ractx.v10 = exec.LookPath("xdg-open")
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Then18() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4 = __ractx.v9, "xdg-open", []string{__ractx.v0}, true
		panic(_ra1ab17906Return)
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906If15() {
	__ractx._ra1ab17906IfInit17()
	if __ractx._ra1ab17906Cond16() {
		__ractx._ra1ab17906Then18()
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906SwitchDefault14() {
	__ractx._ra1ab17906If15()
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Case19() {
	if __ractx._ra1ab17906Case8() {
		__ractx._ra1ab17906CaseBody9()
		return
	} else {
		__ractx._ra1ab17906SwitchDefault14()
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Case20() {
	if __ractx._ra1ab17906Case2() {
		__ractx._ra1ab17906CaseBody3()
		return
	} else {
		__ractx._ra1ab17906Case19()
	}
}
func (__ractx *_ra1ab17906Ctx) _ra1ab17906Switch1() {
	__ractx.t12 = runtime.GOOS
	__ractx._ra1ab17906Case20()
}
func (__ractx *_ra1ab17906Ctx) execute() {
	__ractx._ra1ab17906Switch1()
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4 = "", "", nil, false
		panic(_ra1ab17906Return)
	}
}

var _ra1ab17906Return = &struct{}{}

type _ra1ab17906Loop struct {
	id        int
	breakLoop bool
}
