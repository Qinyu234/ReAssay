package cases

import "testing"

func _ra9d0b8e3bLoopMatches(signal _ra9d0b8e3bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9d0b8e3bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9d0b8e3bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestIntegrationCases(t *testing.T) {
	__ractx := &_ra61f244c6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra61f244c6RecoverReturn(value)
	}()
	defer func() {
		_ra61f244c6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra61f244c6Ctx struct {
	v0     *testing.T
	v1     []string
	v2     error
	v3     string
	v4     Plan
	v5     error
	defers []func()
	t7     []string
}

func (__ractx *_ra61f244c6Ctx) _ra61f244c6Cond2() bool {
	return !Enabled()
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Step4() {
	__ractx.v0.Skipf("set %s=1 to run toolchain integration cases", RunEnv)
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Then3() {
	__ractx._ra61f244c6Step4()
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6If1() {
	if __ractx._ra61f244c6Cond2() {
		__ractx._ra61f244c6Then3()
	}
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Step5() {
	__ractx.v1, __ractx.v2 = Discover(FixtureDir)
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Cond7() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Step9() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Then8() {
	__ractx._ra61f244c6Step9()
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6If6() {
	if __ractx._ra61f244c6Cond7() {
		__ractx._ra61f244c6Then8()
	}
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6RangeValue11() {
	__ractx.t7 = __ractx.v1
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Step13() {
	__ractx.v4, __ractx.v5 = Load(__ractx.v3)
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Cond15() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Step17() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Then16() {
	__ractx._ra61f244c6Step17()
}
