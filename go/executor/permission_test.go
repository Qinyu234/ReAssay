package executor

import (
	"reassay/auth"
	"reassay/perm"
	"testing"
)

func readOnlyCapability(t *testing.T) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{Kinds: []perm.Kind{perm.KindRead},
		Options: auth.Options{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1}})
	if err != nil {
		t.Fatalf("create read-only capability: %v", err)
	}
	return capability
}
func pathScopedCapability(t *testing.T) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{Scope: perm.Scope{PathPrefix: "src"},
		Kinds:   []perm.Kind{perm.KindWrite, perm.KindExecute},
		Options: auth.Options{Write: []string{"src/**"}, MaxBytes: -1, MaxAtoms: -1}})
	if err != nil {
		t.Fatalf("create path-scoped capability: %v", err)
	}
	return capability
}
func TestLocalCapabilityCanDelegate(t *testing.T) {
	__ractx := &_ra1a2db9Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1a2db9RecoverReturn(value)
	}()
	defer func() {
		_ra1a2db9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1a2db9Ctx struct {
	v0     *testing.T
	v1     perm.Capability
	v2     error
	v3     bool
	v4     perm.Kind
	v5     error
	v6     error
	defers []func()
	t8     []perm.Kind
}

func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step1() {
	__ractx.v1, __ractx.v2 = localCapability("s1")
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step5() {
	__ractx.v0.Fatalf("create default capability: %v", __ractx.v2)
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Then4() {
	__ractx._ra1a2db9Step5()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9If2() {
	if __ractx._ra1a2db9Cond3() {
		__ractx._ra1a2db9Then4()
	}
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Cond7() bool {
	return !__ractx.v1.Delegate()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step9() {
	__ractx.v0.Fatal("the root local capability should be delegable")
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Then8() {
	__ractx._ra1a2db9Step9()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9If6() {
	if __ractx._ra1a2db9Cond7() {
		__ractx._ra1a2db9Then8()
	}
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Step10() {
	__ractx.v3 = false
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9RangeValue12() {
	__ractx.t8 = __ractx.v1.Kinds()
}
func (__ractx *_ra1a2db9Ctx) _ra1a2db9Cond15() bool {
	return __ractx.v4 == perm.KindDelegate
}
