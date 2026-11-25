package main

import (
	"os"
	"strings"
)

func (__ractx *_ra5e70127dCtx) _ra5e70127dCond20() bool {
	return !__ractx.v9
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dThen21() {
	panic(_ra5e70127dLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dIf19() {
	if __ractx._ra5e70127dCond20() {
		__ractx._ra5e70127dThen21()
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep22() {
	__ractx.v7 = strings.TrimSpace(__ractx.v7)
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep23() {
	__ractx.v8 = strings.Trim(strings.TrimSpace(__ractx.v8), "\"'")
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dCond25() bool {
	return __ractx.v7 == "" || os.Getenv(__ractx.v7) != ""
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dThen26() {
	panic(_ra5e70127dLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dIf24() {
	if __ractx._ra5e70127dCond25() {
		__ractx._ra5e70127dThen26()
	}
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dStep27() {
	os.Setenv(__ractx.v7, __ractx.v8)
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dLoop13() {
	__ractx._ra5e70127dStep14()
	__ractx._ra5e70127dIf15()
	__ractx._ra5e70127dStep18()
	__ractx._ra5e70127dIf19()
	__ractx._ra5e70127dStep22()
	__ractx._ra5e70127dStep23()
	__ractx._ra5e70127dIf24()
	__ractx._ra5e70127dStep27()
}
func (__ractx *_ra5e70127dCtx) _ra5e70127dFor11() {
	for __ractx._ra5e70127dCond12() {
		if _ra5e70127dRunLoop(1, func() {
			__ractx._ra5e70127dLoop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra5e70127dCtx) execute() {
	__ractx._ra5e70127dStep1()
	__ractx._ra5e70127dIf2()
	__ractx._ra5e70127dStep5()
	__ractx._ra5e70127dStep6()
	__ractx._ra5e70127dIf7()
	__ractx._ra5e70127dStep10()
	__ractx._ra5e70127dFor11()
	{
		__ractx.t0 = __ractx.v3
		panic(_ra5e70127dReturn)
	}
}

var _ra5e70127dReturn = &struct{}{}

type _ra5e70127dLoop struct {
	id        int
	breakLoop bool
}

func _ra5e70127dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5e70127dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5e70127dReturn {
		panic(value)
	}
}
func _ra5e70127dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5e70127dRecoverLoop(id, recover())
	}()
	fn()
	return
}
