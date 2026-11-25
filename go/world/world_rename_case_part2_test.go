package world

import (
	"reflect"
	"strings"
)

func (__ractx *_ra1f23daccCtx) _ra1f23daccCond19() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccThen20() {
	__ractx._ra1f23daccStep21()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIf18() {
	if __ractx._ra1f23daccCond19() {
		__ractx._ra1f23daccThen20()
	}
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccRangeValue23() {
	__ractx.t11 = __ractx.v6
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccCond26() bool {
	return !strings.HasPrefix(__ractx.v9.Name(), ".")
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep28() {
	__ractx.v8 = append(__ractx.v8, __ractx.v9.Name())
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccThen27() {
	__ractx._ra1f23daccStep28()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIf25() {
	if __ractx._ra1f23daccCond26() {
		__ractx._ra1f23daccThen27()
	}
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccLoop24() {
	__ractx._ra1f23daccIf25()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccRange22() {
	__ractx._ra1f23daccRangeValue23()
	for _, __ractx.v9 = range __ractx.t11 {
		if _ra1f23daccRunLoop(1, func() {
			__ractx._ra1f23daccLoop24()
		}) {
			return
		}
	}
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccCond30() bool {
	return !reflect.DeepEqual(__ractx.v8, []string{"A.TXT"})
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccStep32() {
	__ractx.v0.Fatalf("root entries = %v, want [A.TXT]", __ractx.v8)
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccThen31() {
	__ractx._ra1f23daccStep32()
}
func (__ractx *_ra1f23daccCtx) _ra1f23daccIf29() {
	if __ractx._ra1f23daccCond30() {
		__ractx._ra1f23daccThen31()
	}
}
func (__ractx *_ra1f23daccCtx) execute() {
	__ractx._ra1f23daccStep1()
	__ractx._ra1f23daccIf2()
	__ractx._ra1f23daccIf7()
	__ractx._ra1f23daccIf12()
	__ractx._ra1f23daccStep17()
	__ractx._ra1f23daccIf18()
	{
		__ractx.v8 = *new([]string)
	}
	__ractx._ra1f23daccRange22()
	__ractx._ra1f23daccIf29()
}

var _ra1f23daccReturn = &struct{}{}

type _ra1f23daccLoop struct {
	id        int
	breakLoop bool
}

func _ra1f23daccRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
