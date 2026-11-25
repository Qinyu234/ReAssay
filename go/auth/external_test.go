package auth_test

import (
	"reassay/auth"
	"testing"
)

func grant(t *testing.T, opts auth.Options) auth.Rights {
	t.Helper()
	rights, err := auth.Grant(opts)
	if err != nil {
		t.Fatalf("Grant(%+v) failed unexpectedly: %v", opts, err)
	}
	return rights
}
func TestExternalOnlyGrantAndAttenuate(t *testing.T) {
	__ractx := &_ra9431a692Ctx{v0: t}
	defer func() {
		value := recover()
		_ra9431a692RecoverReturn(value)
	}()
	defer func() {
		_ra9431a692RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9431a692Ctx struct {
	v0     *testing.T
	v1     auth.Rights
	v2     auth.Rights
	v3     auth.Rights
	v4     error
	v5     error
	v6     error
	v7     error
	v8     error
	v9     error
	defers []func()
}

func (__ractx *_ra9431a692Ctx) _ra9431a692Step1() {
	__ractx.v1 = grant(__ractx.v0, auth.Options{Read: []string{"src/**"},
		Write: []string{"out/**"}, Exec: []string{"git"}, Net: true, MaxBytes: -1, MaxAtoms: -1})
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond3() bool {
	return __ractx.v1.MaxBytes() != -1 || __ractx.v1.MaxAtoms() != -1
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step5() {
	__ractx.v0.Fatalf("unlimited should read back as -1 through the getter, got %d/%d",
		__ractx.v1.MaxBytes(), __ractx.v1.MaxAtoms())
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then4() {
	__ractx._ra9431a692Step5()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If2() {
	if __ractx._ra9431a692Cond3() {
		__ractx._ra9431a692Then4()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step6() {
	__ractx.v2 = grant(__ractx.v0, auth.Options{Read: []string{"src/a/**"}, MaxBytes: 100, MaxAtoms: 5})
	__ractx.v3, __ractx.v4 = auth.Attenuate(__ractx.v1, __ractx.v2)
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step10() {
	__ractx.v0.Fatalf("session should be within user: %v", __ractx.v4)
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then9() {
	__ractx._ra9431a692Step10()
}
func (__ractx *_ra9431a692Ctx) _ra9431a692If7() {
	if __ractx._ra9431a692Cond8() {
		__ractx._ra9431a692Then9()
	}
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Cond12() bool {
	return __ractx.v3.MaxBytes() != 100 || __ractx.v3.MaxAtoms() != 5
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Step14() {
	__ractx.v0.Fatalf("budget should be preserved after derivation, got %d/%d",
		__ractx.v3.MaxBytes(), __ractx.v3.MaxAtoms())
}
func (__ractx *_ra9431a692Ctx) _ra9431a692Then13() {
	__ractx._ra9431a692Step14()
}
