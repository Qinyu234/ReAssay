package filesystem

import (
	"reassay/world"
	"testing"
)

func TestNegationFlipsAndOrConditions(t *testing.T) {
	__ractx := &_ra39e3cbbfCtx{v0: t}
	defer func() {
		value := recover()
		_ra39e3cbbfRecoverReturn(value)
	}()
	defer func() {
		_ra39e3cbbfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra39e3cbbfCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     error
	v6     bool
	v7     string
	v8     error
	v9     bool
	defers []func()
}

func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, map[string]string{"a.txt": "x\n"})
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "! cat missing.txt && echo reached > out.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond3() bool {
	return __ractx.v3.Exit != 0
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep5() {
	__ractx.v0.Fatalf("exit = %d", __ractx.v3.Exit)
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen4() {
	__ractx._ra39e3cbbfStep5()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf2() {
	if __ractx._ra39e3cbbfCond3() {
		__ractx._ra39e3cbbfThen4()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond7() bool {
	return __ractx.v5 != nil || __ractx.v4 != "reached\n"
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIfInit8() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Read("out.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep10() {
	__ractx.v0.Fatalf("out.txt = %q, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen9() {
	__ractx._ra39e3cbbfStep10()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf6() {
	__ractx._ra39e3cbbfIfInit8()
	if __ractx._ra39e3cbbfCond7() {
		__ractx._ra39e3cbbfThen9()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep11() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "! cat missing.txt || echo skipped > skipped.txt")
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond13() bool {
	return __ractx.v3.Exit != 0
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfStep15() {
	__ractx.v0.Fatalf("exit = %d", __ractx.v3.Exit)
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfThen14() {
	__ractx._ra39e3cbbfStep15()
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIf12() {
	if __ractx._ra39e3cbbfCond13() {
		__ractx._ra39e3cbbfThen14()
	}
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfCond17() bool {
	return __ractx.v6
}
func (__ractx *_ra39e3cbbfCtx) _ra39e3cbbfIfInit18() {
	__ractx.v6, _ = __ractx.v2.ExistsFile("skipped.txt")
}
