package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func TestEditRefusesMissingText(t *testing.T) {
	__ractx := &_ra53dc6b2cCtx{v0: t}
	defer func() {
		value := recover()
		_ra53dc6b2cRecoverReturn(value)
	}()
	defer func() {
		_ra53dc6b2cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra53dc6b2cCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     Reply
	v5     string
	v6     []world.Record
	defers []func()
}

func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"a.txt": "abc"})
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cStep2() {
	__ractx.v4 = __ractx.v1.Edit(context.Background(), "a.txt", "zzz", "x", "")
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cCond4() bool {
	return __ractx.v4.Err == nil || __ractx.v4.Err.Error() != "edit: old text not found in a.txt"
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cStep6() {
	__ractx.v0.Fatalf("err = %v", __ractx.v4.Err)
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cThen5() {
	__ractx._ra53dc6b2cStep6()
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cIf3() {
	if __ractx._ra53dc6b2cCond4() {
		__ractx._ra53dc6b2cThen5()
	}
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cCond8() bool {
	return __ractx.v4.Exit != 1
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cStep10() {
	__ractx.v0.Fatalf("exit = %d", __ractx.v4.Exit)
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cThen9() {
	__ractx._ra53dc6b2cStep10()
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cIf7() {
	if __ractx._ra53dc6b2cCond8() {
		__ractx._ra53dc6b2cThen9()
	}
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cCond12() bool {
	return __ractx.v5 != "abc"
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cIfInit13() {
	__ractx.v5, _ = __ractx.v2.Read("a.txt")
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cStep15() {
	__ractx.v0.Fatalf("content was modified: %q", __ractx.v5)
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cThen14() {
	__ractx._ra53dc6b2cStep15()
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cIf11() {
	__ractx._ra53dc6b2cIfInit13()
	if __ractx._ra53dc6b2cCond12() {
		__ractx._ra53dc6b2cThen14()
	}
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cCond17() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cIfInit18() {
	__ractx.v6, _ = __ractx.v3.Records()
}
func (__ractx *_ra53dc6b2cCtx) _ra53dc6b2cStep20() {
	__ractx.v0.Fatalf("must not enter the chain: %d records", len(__ractx.v6))
}
