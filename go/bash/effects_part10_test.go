package bash

import (
	"context"
	"reassay/world"
	"testing"
)

func _rac1cca1d7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestObservationsSwallowErrors(t *testing.T) {
	__ractx := &_ra9ad1237bCtx{v0: t}
	defer func() {
		value := recover()
		_ra9ad1237bRecoverReturn(value)
	}()
	defer func() {
		_ra9ad1237bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9ad1237bCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     int
	v4     []world.Pair
	defers []func()
}

func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep1() {
	requireGit(__ractx.v0)
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep2() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bCond4() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bThen5() {
	__ractx._ra9ad1237bStep6()
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bIf3() {
	if __ractx._ra9ad1237bCond4() {
		__ractx._ra9ad1237bThen5()
	}
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep7() {
	_, __ractx.v3, __ractx.v4, __ractx.v2 = runExternal(context.Background(),
		__ractx.v1, "", testMount(), []string{"git", "status", "--porcelain"}, nil)
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bCond9() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep11() {
	__ractx.v0.Fatalf("observation failure turned the user command into an error: %v", __ractx.v2)
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bThen10() {
	__ractx._ra9ad1237bStep11()
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bIf8() {
	if __ractx._ra9ad1237bCond9() {
		__ractx._ra9ad1237bThen10()
	}
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bCond13() bool {
	return __ractx.v3 == 0
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep15() {
	__ractx.v0.Fatal("git status should fail outside a repository")
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bThen14() {
	__ractx._ra9ad1237bStep15()
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bIf12() {
	if __ractx._ra9ad1237bCond13() {
		__ractx._ra9ad1237bThen14()
	}
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bCond17() bool {
	return len(__ractx.v4) != 0
}
