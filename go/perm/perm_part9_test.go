package perm

import "testing"

func _rac148807eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac148807eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAllowsChecksScopeAndKind(t *testing.T) {
	__ractx := &_rab9f1a3a2Ctx{v0: t}
	defer func() {
		value := recover()
		_rab9f1a3a2RecoverReturn(value)
	}()
	defer func() {
		_rab9f1a3a2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab9f1a3a2Ctx struct {
	v0     *testing.T
	v1     Capability
	v2     error
	v3     error
	v4     error
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Cond3() bool {
	return __ractx.v2 == nil
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2IfInit4() {
	__ractx.v2 = __ractx.v1.Allows(KindRead, Scope{})
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Step6() {
	__ractx.v0.Fatal("requesting an empty scope (the whole workspace) should be rejected")
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Then5() {
	__ractx._rab9f1a3a2Step6()
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2If2() {
	__ractx._rab9f1a3a2IfInit4()
	if __ractx._rab9f1a3a2Cond3() {
		__ractx._rab9f1a3a2Then5()
	}
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2IfInit9() {
	__ractx.v3 = __ractx.v1.Allows(KindRead, Scope{WorkspaceID: "ws-1",
		PathPrefix: "src/pkg", SessionID: "sess-1", ConfigurationID: "cfg-1"})
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Step11() {
	__ractx.v0.Fatalf("narrowing the scope should be allowed: %v", __ractx.v3)
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Then10() {
	__ractx._rab9f1a3a2Step11()
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2If7() {
	__ractx._rab9f1a3a2IfInit9()
	if __ractx._rab9f1a3a2Cond8() {
		__ractx._rab9f1a3a2Then10()
	}
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Cond13() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2IfInit14() {
	__ractx.v4 = __ractx.v1.Allows(KindRead, Scope{WorkspaceID: "ws-2",
		PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1"})
}
