package gate

import (
	"fmt"
	"strings"
)

func (__ractx *_ra8c719aafCtx) _ra8c719aafThen18() {
	__ractx._ra8c719aafStep19()
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafIf16() {
	if __ractx._ra8c719aafCond17() {
		__ractx._ra8c719aafThen18()
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafRangeValue21() {
	__ractx.t9 = __ractx.v3[:__ractx.v5]
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep23() {
	fmt.Fprintf(&__ractx.v6, "%s:%d:%d: %s\n", __ractx.v7.Path, __ractx.v7.Line, __ractx.v7.Column, __ractx.v7.Text)
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafLoop22() {
	__ractx._ra8c719aafStep23()
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafRange20() {
	__ractx._ra8c719aafRangeValue21()
	for _, __ractx.v7 = range __ractx.t9 {
		if _ra8c719aafRunLoop(1, func() {
			__ractx._ra8c719aafLoop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafCond25() bool {
	return len(__ractx.v3) > __ractx.v5
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep27() {
	fmt.Fprintf(&__ractx.v6, "and %d more not listed\n", len(__ractx.v3)-__ractx.v5)
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafThen26() {
	__ractx._ra8c719aafStep27()
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafIf24() {
	if __ractx._ra8c719aafCond25() {
		__ractx._ra8c719aafThen26()
	}
}
func (__ractx *_ra8c719aafCtx) _ra8c719aafStep28() {
	__ractx.v0.Fatalf("comment and language check failed: %d findings\n%s\n"+
		("how to fix: remove all comments from source files and remove"+
			" all Chinese characters outside top-level README_zh.md."), len(__ractx.v3), __ractx.v6.String())
}
func (__ractx *_ra8c719aafCtx) execute() {
	__ractx._ra8c719aafStep1()
	__ractx._ra8c719aafIf2()
	__ractx._ra8c719aafStep7()
	__ractx._ra8c719aafIf8()
	__ractx._ra8c719aafIf12()
	__ractx._ra8c719aafStep15()
	__ractx._ra8c719aafIf16()
	{
		__ractx.v6 = *new(strings.Builder)
	}
	__ractx._ra8c719aafRange20()
	__ractx._ra8c719aafIf24()
	__ractx._ra8c719aafStep28()
}

var _ra8c719aafReturn = &struct{}{}

type _ra8c719aafLoop struct {
	id        int
	breakLoop bool
}

func _ra8c719aafRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8c719aafRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8c719aafReturn {
		panic(value)
	}
}
func _ra8c719aafRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8c719aafRecoverLoop(id, recover())
	}()
	fn()
	return
}
