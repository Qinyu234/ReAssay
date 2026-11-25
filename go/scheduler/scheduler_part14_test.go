package scheduler

import "strings"

func (__ractx *_ra703bb795Ctx) _ra703bb795Step15() {
	__ractx.v0.Fatalf("prefix length = %d, want at most 5 bytes", len(__ractx.v3))
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Then14() {
	__ractx._ra703bb795Step15()
}
func (__ractx *_ra703bb795Ctx) _ra703bb795If12() {
	if __ractx._ra703bb795Cond13() {
		__ractx._ra703bb795Then14()
	}
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Cond17() bool {
	return !strings.Contains(__ractx.v2, "truncated")
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step19() {
	__ractx.v0.Fatalf("capped output has no truncation note: %q", __ractx.v2)
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Then18() {
	__ractx._ra703bb795Step19()
}
func (__ractx *_ra703bb795Ctx) _ra703bb795If16() {
	if __ractx._ra703bb795Cond17() {
		__ractx._ra703bb795Then18()
	}
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Cond21() bool {
	return CapOutput("hello", 5) != "hello"
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step23() {
	__ractx.v0.Fatal("output at the limit was changed")
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Then22() {
	__ractx._ra703bb795Step23()
}
func (__ractx *_ra703bb795Ctx) _ra703bb795If20() {
	if __ractx._ra703bb795Cond21() {
		__ractx._ra703bb795Then22()
	}
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Cond25() bool {
	return CapOutput("abcdef", 0) != "abcdef"
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Step27() {
	__ractx.v0.Fatal("max 0 must disable the cap")
}
func (__ractx *_ra703bb795Ctx) _ra703bb795Then26() {
	__ractx._ra703bb795Step27()
}
func (__ractx *_ra703bb795Ctx) _ra703bb795If24() {
	if __ractx._ra703bb795Cond25() {
		__ractx._ra703bb795Then26()
	}
}
func (__ractx *_ra703bb795Ctx) execute() {
	__ractx._ra703bb795Step1()
	__ractx._ra703bb795Step2()
	__ractx._ra703bb795If3()
	__ractx._ra703bb795Step7()
	__ractx._ra703bb795If8()
	__ractx._ra703bb795If12()
	__ractx._ra703bb795If16()
	__ractx._ra703bb795If20()
	__ractx._ra703bb795If24()
}

var _ra703bb795Return = &struct{}{}

type _ra703bb795Loop struct {
	id        int
	breakLoop bool
}

func _ra703bb795RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra703bb795RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra703bb795Return {
		panic(value)
	}
}
