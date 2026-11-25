package bash

import (
	"reassay/world"
	"testing"
)

type _ra2c76cb6bCtx struct {
	v0     *testing.T
	v1     map[string]string
	t2     *world.World
	v3     *world.World
	v4     error
	v5     string
	v6     string
	v7     error
	defers []func()
	t9     map[string]string
}

func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bStep1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bStep2() {
	__ractx.v3, __ractx.v4 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bCond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bStep6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bThen5() {
	__ractx._ra2c76cb6bStep6()
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bIf3() {
	if __ractx._ra2c76cb6bCond4() {
		__ractx._ra2c76cb6bThen5()
	}
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bRangeValue8() {
	__ractx.t9 = __ractx.v1
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bCond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bIfInit12() {
	__ractx.v7 = __ractx.v3.WriteBytes(__ractx.v5, []byte(__ractx.v6))
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bStep14() {
	__ractx.v0.Fatalf("seed %s: %v", __ractx.v5, __ractx.v7)
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bThen13() {
	__ractx._ra2c76cb6bStep14()
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bIf10() {
	__ractx._ra2c76cb6bIfInit12()
	if __ractx._ra2c76cb6bCond11() {
		__ractx._ra2c76cb6bThen13()
	}
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bLoop9() {
	__ractx._ra2c76cb6bIf10()
}
func (__ractx *_ra2c76cb6bCtx) _ra2c76cb6bRange7() {
	__ractx._ra2c76cb6bRangeValue8()
	for __ractx.v5, __ractx.v6 = range __ractx.t9 {
		if _ra2c76cb6bRunLoop(1, func() {
			__ractx._ra2c76cb6bLoop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra2c76cb6bCtx) execute() {
	__ractx._ra2c76cb6bStep1()
	__ractx._ra2c76cb6bStep2()
	__ractx._ra2c76cb6bIf3()
	__ractx._ra2c76cb6bRange7()
	{
		__ractx.t2 = __ractx.v3
		panic(_ra2c76cb6bReturn)
	}
}

var _ra2c76cb6bReturn = &struct{}{}

type _ra2c76cb6bLoop struct {
	id        int
	breakLoop bool
}

func _ra2c76cb6bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
