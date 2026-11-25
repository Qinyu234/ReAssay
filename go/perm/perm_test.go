package perm

import (
	"reassay/auth"
	"testing"
)

func testScope() Scope {
	return Scope{WorkspaceID: "ws-1", PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1"}
}
func testOptions() Options {
	return Options{Options: auth.Options{Read: []string{"src/**"},
		Write: []string{"src/**"}, Exec: []string{"go", "git"},
		MaxBytes: 1024, MaxAtoms: 16}, Scope: testScope(), Kinds: []Kind{KindRead, KindWrite, KindExecute}}
}
func mustGrant(t *testing.T, opts Options) Capability {
	t.Helper()
	capability, err := Grant(opts)
	if err != nil {
		t.Fatalf("Grant: %v", err)
	}
	return capability
}
func TestAttenuateNarrows(t *testing.T) {
	__ractx := &_ra2cea2002Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2cea2002RecoverReturn(value)
	}()
	defer func() {
		_ra2cea2002RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2cea2002Ctx struct {
	v0     *testing.T
	v1     Capability
	v2     Options
	v3     Capability
	v4     Capability
	v5     error
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step2() {
	__ractx.v2 = testOptions()
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step3() {
	__ractx.v2.Scope.PathPrefix = "src/pkg"
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step4() {
	__ractx.v2.Kinds = []Kind{KindRead, KindWrite}
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step5() {
	__ractx.v2.MaxBytes = 512
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step6() {
	__ractx.v2.MaxAtoms = 8
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step7() {
	__ractx.v3 = mustGrant(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step8() {
	__ractx.v4, __ractx.v5 = Attenuate(__ractx.v1, __ractx.v3)
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Step12() {
	__ractx.v0.Fatalf("Attenuate: %v", __ractx.v5)
}
func (__ractx *_ra2cea2002Ctx) _ra2cea2002Then11() {
	__ractx._ra2cea2002Step12()
}
