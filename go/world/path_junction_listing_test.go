package world

import (
	"strings"
	"testing"
)

func assertJunctionNotListed(t *testing.T, w *World) {
	__ractx := &_ra8ab2f22Ctx{v0: t, v1: w}
	defer func() {
		value := recover()
		_ra8ab2f22RecoverReturn(value)
	}()
	defer func() {
		_ra8ab2f22RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8ab2f22Ctx struct {
	v0     *testing.T
	v1     *World
	v2     []string
	v3     error
	v4     string
	v5     []string
	v6     string
	defers []func()
	t8     []string
	t9     []string
}

func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Step1() {
	__ractx.v0.Helper()
	__ractx.v2, __ractx.v3 = __ractx.v1.List()
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Then4() {
	__ractx._ra8ab2f22Step5()
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22If2() {
	if __ractx._ra8ab2f22Cond3() {
		__ractx._ra8ab2f22Then4()
	}
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22RangeValue7() {
	__ractx.t8 = __ractx.v2
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Cond10() bool {
	return __ractx.v4 == "link" || strings.HasPrefix(__ractx.v4, "link/")
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Step12() {
	__ractx.v0.Fatalf("junction leaked into List: %v", __ractx.v2)
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Then11() {
	__ractx._ra8ab2f22Step12()
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22If9() {
	if __ractx._ra8ab2f22Cond10() {
		__ractx._ra8ab2f22Then11()
	}
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Loop8() {
	__ractx._ra8ab2f22If9()
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Range6() {
	__ractx._ra8ab2f22RangeValue7()
	for _, __ractx.v4 = range __ractx.t8 {
		if _ra8ab2f22RunLoop(1, func() {
			__ractx._ra8ab2f22Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Step13() {
	__ractx.v5, __ractx.v3 = __ractx.v1.ListDir("")
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Cond15() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Step17() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra8ab2f22Ctx) _ra8ab2f22Then16() {
	__ractx._ra8ab2f22Step17()
}
