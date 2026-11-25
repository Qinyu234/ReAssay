package filesystem

import (
	"reassay/world"
	"testing"
)

func TestUnlinkLeavesNoHiddenCopy(t *testing.T) {
	__ractx := &_racbcee973Ctx{v0: t}
	defer func() {
		value := recover()
		_racbcee973RecoverReturn(value)
	}()
	defer func() {
		_racbcee973RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racbcee973Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_racbcee973Ctx) _racbcee973Step1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
	runScript(__ractx.v0, __ractx.v1, "echo hi > fresh.txt")
}
func (__ractx *_racbcee973Ctx) _racbcee973Cond3() bool {
	return __ractx.v2.IsHidden("fresh.txt")
}
func (__ractx *_racbcee973Ctx) _racbcee973Step5() {
	__ractx.v0.Fatal("not deleted yet, fresh.txt must not be in the hidden set")
}
func (__ractx *_racbcee973Ctx) _racbcee973Then4() {
	__ractx._racbcee973Step5()
}
func (__ractx *_racbcee973Ctx) _racbcee973If2() {
	if __ractx._racbcee973Cond3() {
		__ractx._racbcee973Then4()
	}
}
func (__ractx *_racbcee973Ctx) _racbcee973Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_racbcee973Ctx) _racbcee973IfInit8() {
	_, __ractx.v4 = __ractx.v3.UndoN(__ractx.v2, 1)
}
func (__ractx *_racbcee973Ctx) _racbcee973Step10() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v4)
}
func (__ractx *_racbcee973Ctx) _racbcee973Then9() {
	__ractx._racbcee973Step10()
}
func (__ractx *_racbcee973Ctx) _racbcee973If6() {
	__ractx._racbcee973IfInit8()
	if __ractx._racbcee973Cond7() {
		__ractx._racbcee973Then9()
	}
}
func (__ractx *_racbcee973Ctx) _racbcee973Cond12() bool {
	return __ractx.v2.IsHidden("fresh.txt")
}
func (__ractx *_racbcee973Ctx) _racbcee973Step14() {
	__ractx.v0.Fatal("after undoing a creating write, fresh.txt must not be in hidden")
}
func (__ractx *_racbcee973Ctx) _racbcee973Then13() {
	__ractx._racbcee973Step14()
}
func (__ractx *_racbcee973Ctx) _racbcee973If11() {
	if __ractx._racbcee973Cond12() {
		__ractx._racbcee973Then13()
	}
}
func (__ractx *_racbcee973Ctx) _racbcee973Cond16() bool {
	return __ractx.v5 == nil
}
func (__ractx *_racbcee973Ctx) _racbcee973IfInit17() {
	_, __ractx.v5 = __ractx.v2.ReadBytes("fresh.txt")
}
func (__ractx *_racbcee973Ctx) _racbcee973Step19() {
	__ractx.v0.Fatal("after undoing a creating write, fresh.txt should not exist")
}
func (__ractx *_racbcee973Ctx) _racbcee973Then18() {
	__ractx._racbcee973Step19()
}
