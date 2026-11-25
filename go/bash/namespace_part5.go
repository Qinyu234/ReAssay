package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen16() {
	__ractx._ra5f0df52dIf17()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerRoot, "", false
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf14() {
	if __ractx._ra5f0df52dCond15() {
		__ractx._ra5f0df52dThen16()
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond21() bool {
	return __ractx.v5[0] != __ractx.v0.Owner || __ractx.v5[1] != __ractx.v0.Project
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen22() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerRoot, "", false
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf20() {
	if __ractx._ra5f0df52dCond21() {
		__ractx._ra5f0df52dThen22()
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dRangeValue24() {
	__ractx.t10 = __ractx.v5[2:]
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dCond27() bool {
	return !world.ValidSegment(__ractx.v7)
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dThen28() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerRoot, "", false
		panic(_ra5f0df52dReturn)
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dIf26() {
	if __ractx._ra5f0df52dCond27() {
		__ractx._ra5f0df52dThen28()
	}
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dLoop25() {
	__ractx._ra5f0df52dIf26()
}
func (__ractx *_ra5f0df52dCtx) _ra5f0df52dRange23() {
	__ractx._ra5f0df52dRangeValue24()
	for _, __ractx.v7 = range __ractx.t10 {
		if _ra5f0df52dRunLoop(2, func() {
			__ractx._ra5f0df52dLoop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f0df52dCtx) execute() {
	__ractx._ra5f0df52dIf1()
	__ractx._ra5f0df52dIf4()
	__ractx._ra5f0df52dStep7()
	__ractx._ra5f0df52dRange8()
	__ractx._ra5f0df52dIf14()
	__ractx._ra5f0df52dIf20()
	__ractx._ra5f0df52dRange23()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = LayerTree, strings.Join(__ractx.v5[2:], "/"), true
		panic(_ra5f0df52dReturn)
	}
}

var _ra5f0df52dReturn = &struct{}{}

type _ra5f0df52dLoop struct {
	id        int
	breakLoop bool
}

func _ra5f0df52dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5f0df52dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5f0df52dReturn {
		panic(value)
	}
}
