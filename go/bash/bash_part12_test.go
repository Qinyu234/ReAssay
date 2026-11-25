package bash

import (
	"reassay/world"
	"testing"
)

func _ra9726480aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestMvNeedsExistingParent(t *testing.T) {
	__ractx := &_ra2bf65717Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2bf65717RecoverReturn(value)
	}()
	defer func() {
		_ra2bf65717RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2bf65717Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     error
	v4     int
	v5     []world.Pair
	v6     bool
	v7     []string
	defers []func()
}

func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then4() {
	__ractx._ra2bf65717Step5()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If2() {
	if __ractx._ra2bf65717Cond3() {
		__ractx._ra2bf65717Then4()
	}
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond7() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717IfInit8() {
	__ractx.v3 = __ractx.v1.WriteBytes("src", []byte("x"))
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then9() {
	__ractx._ra2bf65717Step10()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If6() {
	__ractx._ra2bf65717IfInit8()
	if __ractx._ra2bf65717Cond7() {
		__ractx._ra2bf65717Then9()
	}
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step11() {
	__ractx.v4, __ractx.v5, __ractx.v2 = runOne(__ractx.v0, __ractx.v1, "mv src a/dst")
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond13() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Step15() {
	__ractx.v0.Fatal("mv succeeded with a missing target parent directory")
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Then14() {
	__ractx._ra2bf65717Step15()
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717If12() {
	if __ractx._ra2bf65717Cond13() {
		__ractx._ra2bf65717Then14()
	}
}
func (__ractx *_ra2bf65717Ctx) _ra2bf65717Cond17() bool {
	return __ractx.v4 != 1
}
