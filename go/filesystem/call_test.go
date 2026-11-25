package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func TestRunRecordsCallID(t *testing.T) {
	__ractx := &_ra5e781960Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5e781960RecoverReturn(value)
	}()
	defer func() {
		_ra5e781960RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5e781960Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     world.Record
	v5     bool
	v6     error
	defers []func()
}

func (__ractx *_ra5e781960Ctx) _ra5e781960Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Cond3() bool {
	return __ractx.v3.Err != nil
}
func (__ractx *_ra5e781960Ctx) _ra5e781960IfInit4() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "echo hi > a.txt", "c1")
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Step6() {
	__ractx.v0.Fatalf("run: %v", __ractx.v3.Err)
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Then5() {
	__ractx._ra5e781960Step6()
}
func (__ractx *_ra5e781960Ctx) _ra5e781960If2() {
	__ractx._ra5e781960IfInit4()
	if __ractx._ra5e781960Cond3() {
		__ractx._ra5e781960Then5()
	}
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Step7() {
	__ractx.v4, __ractx.v5, __ractx.v6 = __ractx.v2.Tail()
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Cond9() bool {
	return __ractx.v6 != nil || !__ractx.v5
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Step11() {
	__ractx.v0.Fatalf("tail: ok=%v err=%v", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Then10() {
	__ractx._ra5e781960Step11()
}
func (__ractx *_ra5e781960Ctx) _ra5e781960If8() {
	if __ractx._ra5e781960Cond9() {
		__ractx._ra5e781960Then10()
	}
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Cond13() bool {
	return __ractx.v4.Call != "c1"
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Step15() {
	__ractx.v0.Fatalf("chain tail call = %q, want c1", __ractx.v4.Call)
}
func (__ractx *_ra5e781960Ctx) _ra5e781960Then14() {
	__ractx._ra5e781960Step15()
}
func (__ractx *_ra5e781960Ctx) _ra5e781960If12() {
	if __ractx._ra5e781960Cond13() {
		__ractx._ra5e781960Then14()
	}
}
func (__ractx *_ra5e781960Ctx) execute() {
	__ractx._ra5e781960Step1()
	__ractx._ra5e781960If2()
	__ractx._ra5e781960Step7()
	__ractx._ra5e781960If8()
	__ractx._ra5e781960If12()
}

var _ra5e781960Return = &struct{}{}
