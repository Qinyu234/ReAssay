package perm

import "testing"

func kindSet(kinds []Kind) map[Kind]bool {
	set := make(map[Kind]bool, len(kinds))
	for _, kind := range kinds {
		set[kind] = true
	}
	return set
}
func TestNarrowRebindsChildSession(t *testing.T) {
	__ractx := &_ra94360514Ctx{v0: t}
	defer func() {
		value := recover()
		_ra94360514RecoverReturn(value)
	}()
	defer func() {
		_ra94360514RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra94360514Ctx struct {
	v0     *testing.T
	v1     Capability
	v2     Capability
	v3     error
	defers []func()
}

func (__ractx *_ra94360514Ctx) _ra94360514Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, testOptions())
}
func (__ractx *_ra94360514Ctx) _ra94360514Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Narrow("sess-child", false)
}
func (__ractx *_ra94360514Ctx) _ra94360514Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra94360514Ctx) _ra94360514Step6() {
	__ractx.v0.Fatalf("Narrow: %v", __ractx.v3)
}
func (__ractx *_ra94360514Ctx) _ra94360514Then5() {
	__ractx._ra94360514Step6()
}
func (__ractx *_ra94360514Ctx) _ra94360514If3() {
	if __ractx._ra94360514Cond4() {
		__ractx._ra94360514Then5()
	}
}
func (__ractx *_ra94360514Ctx) _ra94360514Cond8() bool {
	return __ractx.v2.Scope().SessionID != "sess-child"
}
func (__ractx *_ra94360514Ctx) _ra94360514Step10() {
	__ractx.v0.Fatalf("child session = %q, want sess-child", __ractx.v2.Scope().SessionID)
}
func (__ractx *_ra94360514Ctx) _ra94360514Then9() {
	__ractx._ra94360514Step10()
}
func (__ractx *_ra94360514Ctx) _ra94360514If7() {
	if __ractx._ra94360514Cond8() {
		__ractx._ra94360514Then9()
	}
}
func (__ractx *_ra94360514Ctx) _ra94360514Cond12() bool {
	return _raAny(func() bool {
		return __ractx.v2.Scope().WorkspaceID != __ractx.v1.Scope().WorkspaceID
	}, func() bool {
		return __ractx.v2.Scope().PathPrefix != __ractx.v1.Scope().PathPrefix
	}, func() bool {
		return __ractx.v2.Scope().ConfigurationID != __ractx.v1.Scope().ConfigurationID
	})
}
func (__ractx *_ra94360514Ctx) _ra94360514Step14() {
	__ractx.v0.Fatalf("scope outside the session was modified: parent %+v, child %+v",
		__ractx.v1.Scope(), __ractx.v2.Scope())
}
func (__ractx *_ra94360514Ctx) _ra94360514Then13() {
	__ractx._ra94360514Step14()
}
func (__ractx *_ra94360514Ctx) _ra94360514If11() {
	if __ractx._ra94360514Cond12() {
		__ractx._ra94360514Then13()
	}
}
func (__ractx *_ra94360514Ctx) _ra94360514Cond16() bool {
	return __ractx.v1.Scope().SessionID != "sess-1"
}
func (__ractx *_ra94360514Ctx) _ra94360514Step18() {
	__ractx.v0.Fatalf("Narrow modified the parent capability: %q", __ractx.v1.Scope().SessionID)
}
