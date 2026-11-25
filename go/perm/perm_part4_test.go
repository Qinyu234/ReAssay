package perm

import "testing"

func TestAttenuateRejectsDelegateAddition(t *testing.T) {
	__ractx := &_ra8f875fb9Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8f875fb9RecoverReturn(value)
	}()
	defer func() {
		_ra8f875fb9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8f875fb9Ctx struct {
	v0     *testing.T
	v1     Capability
	v2     Options
	v3     Capability
	v4     error
	v5     Options
	v6     Capability
	v7     error
	v8     Options
	v9     error
	defers []func()
}

func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step2() {
	__ractx.v2 = testOptions()
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step3() {
	__ractx.v2.Delegate = true
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step4() {
	__ractx.v3 = mustGrant(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Cond6() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9IfInit7() {
	_, __ractx.v4 = Attenuate(__ractx.v1, __ractx.v3)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step9() {
	__ractx.v0.Fatal("adding delegate should be rejected")
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Then8() {
	__ractx._ra8f875fb9Step9()
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9If5() {
	__ractx._ra8f875fb9IfInit7()
	if __ractx._ra8f875fb9Cond6() {
		__ractx._ra8f875fb9Then8()
	}
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step10() {
	__ractx.v5 = testOptions()
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step11() {
	__ractx.v5.Delegate = true
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step12() {
	__ractx.v6 = mustGrant(__ractx.v0, __ractx.v5)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Cond14() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9IfInit15() {
	_, __ractx.v7 = Attenuate(__ractx.v6, __ractx.v3)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step17() {
	__ractx.v0.Fatalf("keeping delegate should not fail: %v", __ractx.v7)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Then16() {
	__ractx._ra8f875fb9Step17()
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9If13() {
	__ractx._ra8f875fb9IfInit15()
	if __ractx._ra8f875fb9Cond14() {
		__ractx._ra8f875fb9Then16()
	}
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step18() {
	__ractx.v8 = testOptions()
}
