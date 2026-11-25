package perm

import (
	"reassay/auth"
	"testing"
)

type _rabf50c199Ctx struct {
	v0     *testing.T
	v1     Capability
	v2     error
	v3     error
	v4     error
	v5     Capability
	v6     error
	v7     error
	v8     Capability
	defers []func()
}

func (__ractx *_rabf50c199Ctx) _rabf50c199Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond3() bool {
	return __ractx.v2 == nil
}
func (__ractx *_rabf50c199Ctx) _rabf50c199IfInit4() {
	_, __ractx.v2 = __ractx.v1.Narrow("sess-child", true)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step6() {
	__ractx.v0.Fatal("the child capability cannot add delegate when the parent lacks it")
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Then5() {
	__ractx._rabf50c199Step6()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If2() {
	__ractx._rabf50c199IfInit4()
	if __ractx._rabf50c199Cond3() {
		__ractx._rabf50c199Then5()
	}
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond8() bool {
	return __ractx.v3 == nil
}
func (__ractx *_rabf50c199Ctx) _rabf50c199IfInit9() {
	_, __ractx.v3 = __ractx.v1.Narrow("", false)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step11() {
	__ractx.v0.Fatal("an empty child session would degrade to a whole-session scop" + "e and should be rejected")
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Then10() {
	__ractx._rabf50c199Step11()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If7() {
	__ractx._rabf50c199IfInit9()
	if __ractx._rabf50c199Cond8() {
		__ractx._rabf50c199Then10()
	}
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond13() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rabf50c199Ctx) _rabf50c199IfInit14() {
	_, __ractx.v4 = __ractx.v1.Narrow("sess\x00child", false)
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step16() {
	__ractx.v0.Fatal("a session identifier containing control characters should be rejected")
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Then15() {
	__ractx._rabf50c199Step16()
}
func (__ractx *_rabf50c199Ctx) _rabf50c199If12() {
	__ractx._rabf50c199IfInit14()
	if __ractx._rabf50c199Cond13() {
		__ractx._rabf50c199Then15()
	}
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step17() {
	__ractx.v5, __ractx.v6 = Grant(Options{Options: auth.Options{Read: []string{"src/**"},
		MaxBytes: 1024, MaxAtoms: 16}, Kinds: []Kind{KindRead}})
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabf50c199Ctx) _rabf50c199Step21() {
	__ractx.v0.Fatalf("create a parent capability without a session: %v", __ractx.v6)
}
