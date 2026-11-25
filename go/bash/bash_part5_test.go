package bash

import (
	"context"
	"reassay/world"
	"testing"
)

type _ra658bad95Ctx struct {
	v0     *testing.T
	v1     string
	v2     *world.World
	v3     error
	v4     *Script
	v5     Mount
	v6     int
	v7     bool
	v8     bool
	defers []func()
	t10    []string
}

func (__ractx *_ra658bad95Ctx) _ra658bad95RangeValue2() {
	__ractx.t10 = []string{">", ">>"}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step4() {
	__ractx.v2, __ractx.v3 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Cond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step8() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Then7() {
	__ractx._ra658bad95Step8()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95If5() {
	if __ractx._ra658bad95Cond6() {
		__ractx._ra658bad95Then7()
	}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step9() {
	__ractx.v4, __ractx.v3 = ParseScript("echo x " + __ractx.v1 + " a/b")
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Cond11() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step13() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Then12() {
	__ractx._ra658bad95Step13()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95If10() {
	if __ractx._ra658bad95Cond11() {
		__ractx._ra658bad95Then12()
	}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step14() {
	__ractx.v5 = testMount()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step15() {
	_, __ractx.v6, _, _, __ractx.v3 = Run(context.Background(),
		__ractx.v2, __ractx.v4.Atoms[0], __ractx.v5.Path(), __ractx.v5)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Cond17() bool {
	return __ractx.v3 == nil || __ractx.v3.Error() != "bash: a/b: No such file or directory"
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step19() {
	__ractx.v0.Fatalf("%s: err = %v", __ractx.v1, __ractx.v3)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Then18() {
	__ractx._ra658bad95Step19()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95If16() {
	if __ractx._ra658bad95Cond17() {
		__ractx._ra658bad95Then18()
	}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Cond21() bool {
	return __ractx.v6 != 1
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step23() {
	__ractx.v0.Fatalf("%s: exit = %d", __ractx.v1, __ractx.v6)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Then22() {
	__ractx._ra658bad95Step23()
}
