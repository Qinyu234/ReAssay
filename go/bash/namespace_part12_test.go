package bash

import (
	"reassay/world"
	"testing"
)

func TestDotDotWalksUpAndClampsAtRoot(t *testing.T) {
	__ractx := &_ra240f056bCtx{v0: t}
	defer func() {
		value := recover()
		_ra240f056bRecoverReturn(value)
	}()
	defer func() {
		_ra240f056bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra240f056bCtx struct {
	v0 *testing.T
	v1 *world.World
	v2 Mount
	v3 []struct {
		from string
		want string
	}
	v4 struct {
		from string
		want string
	}
	v5     string
	v6     int
	v7     error
	defers []func()
	t9     []struct {
		from string
		want string
	}
}

func (__ractx *_ra240f056bCtx) _ra240f056bStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, nil)
}
func (__ractx *_ra240f056bCtx) _ra240f056bStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_ra240f056bCtx) _ra240f056bStep3() {
	__ractx.v3 = []struct {
		from string
		want string
	}{{__ractx.v2.Path(), "/alice"}, {"/alice", "/"}, {"/", "/"}}
}
func (__ractx *_ra240f056bCtx) _ra240f056bRangeValue5() {
	__ractx.t9 = __ractx.v3
}
func (__ractx *_ra240f056bCtx) _ra240f056bStep7() {
	_, __ractx.v5, __ractx.v6, __ractx.v7 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v4.from, "cd .. ; pwd")
}
func (__ractx *_ra240f056bCtx) _ra240f056bCond9() bool {
	return __ractx.v7 != nil || __ractx.v6 != 0
}
func (__ractx *_ra240f056bCtx) _ra240f056bStep11() {
	__ractx.v0.Fatalf("from %q: exit = %d, err = %v", __ractx.v4.from, __ractx.v6, __ractx.v7)
}
func (__ractx *_ra240f056bCtx) _ra240f056bThen10() {
	__ractx._ra240f056bStep11()
}
func (__ractx *_ra240f056bCtx) _ra240f056bIf8() {
	if __ractx._ra240f056bCond9() {
		__ractx._ra240f056bThen10()
	}
}
func (__ractx *_ra240f056bCtx) _ra240f056bCond13() bool {
	return __ractx.v5 != __ractx.v4.want
}
func (__ractx *_ra240f056bCtx) _ra240f056bStep15() {
	__ractx.v0.Errorf("from %q: cwd = %q, want %q", __ractx.v4.from, __ractx.v5, __ractx.v4.want)
}
func (__ractx *_ra240f056bCtx) _ra240f056bThen14() {
	__ractx._ra240f056bStep15()
}
func (__ractx *_ra240f056bCtx) _ra240f056bIf12() {
	if __ractx._ra240f056bCond13() {
		__ractx._ra240f056bThen14()
	}
}
func (__ractx *_ra240f056bCtx) _ra240f056bLoop6() {
	__ractx._ra240f056bStep7()
	__ractx._ra240f056bIf8()
	__ractx._ra240f056bIf12()
}
