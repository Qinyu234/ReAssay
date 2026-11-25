package agent

import "strings"

func (__ractx *_ra13faef42Ctx) _ra13faef42Step22() {
	__ractx.v0.Fatalf("note leaked host temp directory fragment %q: %q", __ractx.v4, __ractx.v3)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Then21() {
	__ractx._ra13faef42Step22()
}
func (__ractx *_ra13faef42Ctx) _ra13faef42If19() {
	if __ractx._ra13faef42Cond20() {
		__ractx._ra13faef42Then21()
	}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Loop15() {
	__ractx._ra13faef42If16()
	__ractx._ra13faef42If19()
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Range13() {
	__ractx._ra13faef42RangeValue14()
	for _, __ractx.v4 = range __ractx.t7 {
		if _ra13faef42RunLoop(1, func() {
			__ractx._ra13faef42Loop15()
		}) {
			return
		}
	}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42RangeValue24() {
	__ractx.t8 = []string{"truncated", "2000", "50KB", "head", "tail", "sed"}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Cond27() bool {
	return !strings.Contains(__ractx.v3, __ractx.v5)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Step29() {
	__ractx.v0.Fatalf("note is missing %q: %q", __ractx.v5, __ractx.v3)
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Then28() {
	__ractx._ra13faef42Step29()
}
func (__ractx *_ra13faef42Ctx) _ra13faef42If26() {
	if __ractx._ra13faef42Cond27() {
		__ractx._ra13faef42Then28()
	}
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Loop25() {
	__ractx._ra13faef42If26()
}
func (__ractx *_ra13faef42Ctx) _ra13faef42Range23() {
	__ractx._ra13faef42RangeValue24()
	for _, __ractx.v5 = range __ractx.t8 {
		if _ra13faef42RunLoop(2, func() {
			__ractx._ra13faef42Loop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra13faef42Ctx) execute() {
	__ractx._ra13faef42Step1()
	__ractx._ra13faef42Step2()
	__ractx._ra13faef42If3()
	__ractx._ra13faef42Step7()
	__ractx._ra13faef42Step8()
	__ractx._ra13faef42If9()
	__ractx._ra13faef42Range13()
	__ractx._ra13faef42Range23()
}

var _ra13faef42Return = &struct{}{}

type _ra13faef42Loop struct {
	id        int
	breakLoop bool
}

func _ra13faef42RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra13faef42RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra13faef42Return {
		panic(value)
	}
}
func _ra13faef42RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra13faef42RecoverLoop(id, recover())
	}()
	fn()
	return
}
