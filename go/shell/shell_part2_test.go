package shell

import "strings"

func (__ractx *_ra706450d0Ctx) _ra706450d0If8() {
	if __ractx._ra706450d0Cond9() {
		__ractx._ra706450d0Then10()
	}
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Cond13() bool {
	return __ractx.v3.name != __ractx.v2
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step15() {
	__ractx.v0.Fatalf("argv[0] = %q, want %q", __ractx.v3.name, __ractx.v2)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Then14() {
	__ractx._ra706450d0Step15()
}
func (__ractx *_ra706450d0Ctx) _ra706450d0If12() {
	if __ractx._ra706450d0Cond13() {
		__ractx._ra706450d0Then14()
	}
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Cond17() bool {
	return !hasArg(__ractx.v3.args, "--app="+__ractx.v4)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step19() {
	__ractx.v0.Fatalf("argv does not contain --app=%s: %v", __ractx.v4, __ractx.v3.args)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Then18() {
	__ractx._ra706450d0Step19()
}
func (__ractx *_ra706450d0Ctx) _ra706450d0If16() {
	if __ractx._ra706450d0Cond17() {
		__ractx._ra706450d0Then18()
	}
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Cond21() bool {
	return !strings.Contains(__ractx.v5, __ractx.v2)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step23() {
	__ractx.v0.Fatalf("how = %q, should mention REASSAY_BROWSER", __ractx.v5)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Then22() {
	__ractx._ra706450d0Step23()
}
func (__ractx *_ra706450d0Ctx) _ra706450d0If20() {
	if __ractx._ra706450d0Cond21() {
		__ractx._ra706450d0Then22()
	}
}
func (__ractx *_ra706450d0Ctx) execute() {
	__ractx._ra706450d0Step1()
	__ractx._ra706450d0Step2()
	__ractx._ra706450d0Step3()
	__ractx._ra706450d0Step4()
	__ractx._ra706450d0Step5()
	__ractx._ra706450d0Step6()
	__ractx._ra706450d0Step7()
	__ractx._ra706450d0If8()
	__ractx._ra706450d0If12()
	__ractx._ra706450d0If16()
	__ractx._ra706450d0If20()
}

var _ra706450d0Return = &struct{}{}

type _ra706450d0Loop struct {
	id        int
	breakLoop bool
}

func _ra706450d0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra706450d0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra706450d0Return {
		panic(value)
	}
}
func _ra706450d0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra706450d0RecoverLoop(id, recover())
	}()
	fn()
	return
}
