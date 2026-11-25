package bash

import (
	"context"
	"reassay/world"
	"testing"
)

func _racc903eb9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racc903eb9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRedirectAfterMkdirP(t *testing.T) {
	__ractx := &_ra7371aca5Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7371aca5RecoverReturn(value)
	}()
	defer func() {
		_ra7371aca5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7371aca5Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     *Script
	v4     Mount
	v5     string
	v6     Atom
	v7     int
	v8     string
	v9     error
	v10    string
	defers []func()
	t12    []Atom
}

func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Then4() {
	__ractx._ra7371aca5Step5()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5If2() {
	if __ractx._ra7371aca5Cond3() {
		__ractx._ra7371aca5Then4()
	}
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step6() {
	__ractx.v3, __ractx.v2 = ParseScript("mkdir -p a && echo x > a/b")
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Then9() {
	__ractx._ra7371aca5Step10()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5If7() {
	if __ractx._ra7371aca5Cond8() {
		__ractx._ra7371aca5Then9()
	}
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step11() {
	__ractx.v4 = testMount()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step12() {
	__ractx.v5 = __ractx.v4.Path()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5RangeValue14() {
	__ractx.t12 = __ractx.v3.Atoms
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step16() {
	_, __ractx.v7, _, __ractx.v8, __ractx.v9 = Run(context.Background(), __ractx.v1, __ractx.v6, __ractx.v5, __ractx.v4)
}
