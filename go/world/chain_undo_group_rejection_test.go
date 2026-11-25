package world

import (
	"strings"
	"testing"
)

func TestUndoGroupRefusesNonTail(t *testing.T) {
	__ractx := &_ra53cc5f3dCtx{v0: t}
	defer func() {
		value := recover()
		_ra53cc5f3dRecoverReturn(value)
	}()
	defer func() {
		_ra53cc5f3dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra53cc5f3dCtx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     bool
	defers []func()
}

func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dThen4() {
	__ractx._ra53cc5f3dStep5()
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dIf2() {
	if __ractx._ra53cc5f3dCond3() {
		__ractx._ra53cc5f3dThen4()
	}
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dStep6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "b.txt", "b", "g2")
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dCond8() bool {
	return __ractx.v4 == nil || !strings.Contains(__ractx.v4.Error(),
		"group g1 is not at the chain tail; cannot undo only it")
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dIfInit9() {
	_, __ractx.v4 = __ractx.v2.UndoGroup(__ractx.v1, "g1")
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dStep11() {
	__ractx.v0.Fatalf("err = %v", __ractx.v4)
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dThen10() {
	__ractx._ra53cc5f3dStep11()
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dIf7() {
	__ractx._ra53cc5f3dIfInit9()
	if __ractx._ra53cc5f3dCond8() {
		__ractx._ra53cc5f3dThen10()
	}
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dCond13() bool {
	return !__ractx.v5
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dIfInit14() {
	__ractx.v5, _ = __ractx.v1.ExistsFile("b.txt")
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dStep16() {
	__ractx.v0.Fatal("the world should not change after a rejection")
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dThen15() {
	__ractx._ra53cc5f3dStep16()
}
func (__ractx *_ra53cc5f3dCtx) _ra53cc5f3dIf12() {
	__ractx._ra53cc5f3dIfInit14()
	if __ractx._ra53cc5f3dCond13() {
		__ractx._ra53cc5f3dThen15()
	}
}
func (__ractx *_ra53cc5f3dCtx) execute() {
	__ractx._ra53cc5f3dStep1()
	__ractx._ra53cc5f3dIf2()
	__ractx._ra53cc5f3dStep6()
	__ractx._ra53cc5f3dIf7()
	__ractx._ra53cc5f3dIf12()
}
