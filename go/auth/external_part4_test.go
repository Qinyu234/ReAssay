package auth_test

import (
	"reassay/auth"
	"testing"
)

type _ra30d03f1fCtx struct {
	v0     *testing.T
	v1     auth.Rights
	v2     error
	v3     error
	v4     error
	v5     auth.Rights
	v6     error
	v7     auth.Rights
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond2() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIfInit3() {
	__ractx.v2 = __ractx.v1.AllowsRead("a.txt")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep5() {
	__ractx.v0.Fatal("zero value must not allow reads")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen4() {
	__ractx._ra30d03f1fStep5()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf1() {
	__ractx._ra30d03f1fIfInit3()
	if __ractx._ra30d03f1fCond2() {
		__ractx._ra30d03f1fThen4()
	}
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond7() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIfInit8() {
	__ractx.v3 = __ractx.v1.AllowsWrite("a.txt")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep10() {
	__ractx.v0.Fatal("zero value must not allow writes")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen9() {
	__ractx._ra30d03f1fStep10()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf6() {
	__ractx._ra30d03f1fIfInit8()
	if __ractx._ra30d03f1fCond7() {
		__ractx._ra30d03f1fThen9()
	}
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond12() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIfInit13() {
	__ractx.v4 = __ractx.v1.AllowsExec("git")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep15() {
	__ractx.v0.Fatal("zero value must not allow exec")
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen14() {
	__ractx._ra30d03f1fStep15()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf11() {
	__ractx._ra30d03f1fIfInit13()
	if __ractx._ra30d03f1fCond12() {
		__ractx._ra30d03f1fThen14()
	}
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fCond17() bool {
	return __ractx.v1.MaxBytes() != 0 || __ractx.v1.MaxAtoms() != 0
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fStep19() {
	__ractx.v0.Fatalf("zero-value budget should be 0, got %d/%d", __ractx.v1.MaxBytes(), __ractx.v1.MaxAtoms())
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fThen18() {
	__ractx._ra30d03f1fStep19()
}
func (__ractx *_ra30d03f1fCtx) _ra30d03f1fIf16() {
	if __ractx._ra30d03f1fCond17() {
		__ractx._ra30d03f1fThen18()
	}
}
