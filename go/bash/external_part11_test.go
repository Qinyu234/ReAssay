package bash

import (
	"context"
	"reassay/world"
	"testing"
)

type _ra470bc1aCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     string
	v4     error
	v5     string
	v6     int
	v7     []world.Pair
	v8     error
	v9     string
	defers []func()
	t11    []string
	t12    []string
}

func (__ractx *_ra470bc1aCtx) _ra470bc1aStep1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen4() {
	__ractx._ra470bc1aStep5()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIf2() {
	if __ractx._ra470bc1aCond3() {
		__ractx._ra470bc1aThen4()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aRangeValue7() {
	__ractx.t11 = []string{"a.txt", "b.txt"}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIfInit11() {
	__ractx.v4 = __ractx.v1.WriteBytes(__ractx.v3, []byte(__ractx.v3))
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep13() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen12() {
	__ractx._ra470bc1aStep13()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aIf9() {
	__ractx._ra470bc1aIfInit11()
	if __ractx._ra470bc1aCond10() {
		__ractx._ra470bc1aThen12()
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aLoop8() {
	__ractx._ra470bc1aIf9()
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aRange6() {
	__ractx._ra470bc1aRangeValue7()
	for _, __ractx.v3 = range __ractx.t11 {
		if _ra470bc1aRunLoop(1, func() {
			__ractx._ra470bc1aLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep14() {
	__ractx.v0.Setenv("REASSAY_MAX_FILES", "1")
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep15() {
	__ractx.v5 = "program-ran.txt"
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep16() {
	_, __ractx.v6, __ractx.v7, __ractx.v2 = runExternal(context.Background(),
		__ractx.v1, "", testMount(), markerCommand(__ractx.v5), nil)
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aCond18() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aStep20() {
	__ractx.v0.Fatal("file count exceeded the limit but the external program was not rejected")
}
func (__ractx *_ra470bc1aCtx) _ra470bc1aThen19() {
	__ractx._ra470bc1aStep20()
}
