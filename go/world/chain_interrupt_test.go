package world

import "testing"

func TestInterruptMarker(t *testing.T) {
	__ractx := &_ra76a8153Ctx{v0: t}
	defer func() {
		value := recover()
		_ra76a8153RecoverReturn(value)
	}()
	defer func() {
		_ra76a8153RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra76a8153Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     *Chain
	v4     bool
	v5     error
	v6     error
	v7     Interrupt
	v8     bool
	v9     error
	v10    bool
	v11    error
	v12    error
	defers []func()
}

func (__ractx *_ra76a8153Ctx) _ra76a8153Step1() {
	__ractx.v1, __ractx.v2 = Open(__ractx.v0.TempDir())
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then4() {
	__ractx._ra76a8153Step5()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If2() {
	if __ractx._ra76a8153Cond3() {
		__ractx._ra76a8153Then4()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step6() {
	__ractx.v3, __ractx.v2 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then9() {
	__ractx._ra76a8153Step10()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If7() {
	if __ractx._ra76a8153Cond8() {
		__ractx._ra76a8153Then9()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond12() bool {
	return __ractx.v5 != nil || __ractx.v4
}
func (__ractx *_ra76a8153Ctx) _ra76a8153IfInit13() {
	_, __ractx.v4, __ractx.v5 = __ractx.v3.Interrupted()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step15() {
	__ractx.v0.Fatalf("no marker expected at start: ok=%v err=%v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then14() {
	__ractx._ra76a8153Step15()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If11() {
	__ractx._ra76a8153IfInit13()
	if __ractx._ra76a8153Cond12() {
		__ractx._ra76a8153Then14()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond17() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra76a8153Ctx) _ra76a8153IfInit18() {
	__ractx.v6 = __ractx.v3.Begin("write a.txt")
}
