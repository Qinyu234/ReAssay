package bash

import "strings"

func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Cond5() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step7() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Then6() {
	__ractx._ra1ca5efd6Step7()
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6If4() {
	if __ractx._ra1ca5efd6Cond5() {
		__ractx._ra1ca5efd6Then6()
	}
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Cond9() bool {
	return __ractx.v4 != "/alice/proj"
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step11() {
	__ractx.v0.Fatalf("cwd = %q", __ractx.v4)
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Then10() {
	__ractx._ra1ca5efd6Step11()
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6If8() {
	if __ractx._ra1ca5efd6Cond9() {
		__ractx._ra1ca5efd6Then10()
	}
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Cond13() bool {
	return __ractx.v3 != "a.txt\nd/\n/alice/proj\n"
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step15() {
	__ractx.v0.Fatalf("output = %q", __ractx.v3)
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Then14() {
	__ractx._ra1ca5efd6Step15()
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6If12() {
	if __ractx._ra1ca5efd6Cond13() {
		__ractx._ra1ca5efd6Then14()
	}
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Cond17() bool {
	return strings.Contains(__ractx.v3, __ractx.v1.Root())
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Step19() {
	__ractx.v0.Fatalf("pwd leaked the host root: %q", __ractx.v3)
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6Then18() {
	__ractx._ra1ca5efd6Step19()
}
func (__ractx *_ra1ca5efd6Ctx) _ra1ca5efd6If16() {
	if __ractx._ra1ca5efd6Cond17() {
		__ractx._ra1ca5efd6Then18()
	}
}
func (__ractx *_ra1ca5efd6Ctx) execute() {
	__ractx._ra1ca5efd6Step1()
	__ractx._ra1ca5efd6Step2()
	__ractx._ra1ca5efd6Step3()
	__ractx._ra1ca5efd6If4()
	__ractx._ra1ca5efd6If8()
	__ractx._ra1ca5efd6If12()
	__ractx._ra1ca5efd6If16()
}

var _ra1ca5efd6Return = &struct{}{}

type _ra1ca5efd6Loop struct {
	id        int
	breakLoop bool
}

func _ra1ca5efd6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
