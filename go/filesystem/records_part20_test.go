package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func TestRefusedWriteLeavesNoRecord(t *testing.T) {
	__ractx := &_ra8711dacfCtx{v0: t}
	defer func() {
		value := recover()
		_ra8711dacfRecoverReturn(value)
	}()
	defer func() {
		_ra8711dacfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8711dacfCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     []world.Record
	v5     error
	defers []func()
}

func (__ractx *_ra8711dacfCtx) _ra8711dacfStep1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfStep2() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "echo secret > .hidden", "call-dot")
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfCond4() bool {
	return __ractx.v3.Err == nil && __ractx.v3.Exit == 0
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfStep6() {
	__ractx.v0.Fatal("paths starting with a dot should be rejected")
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfThen5() {
	__ractx._ra8711dacfStep6()
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfIf3() {
	if __ractx._ra8711dacfCond4() {
		__ractx._ra8711dacfThen5()
	}
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfStep7() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Records()
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfStep11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfThen10() {
	__ractx._ra8711dacfStep11()
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfIf8() {
	if __ractx._ra8711dacfCond9() {
		__ractx._ra8711dacfThen10()
	}
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfCond13() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfStep15() {
	__ractx.v0.Fatalf("the denied write left %d records", len(__ractx.v4))
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfThen14() {
	__ractx._ra8711dacfStep15()
}
func (__ractx *_ra8711dacfCtx) _ra8711dacfIf12() {
	if __ractx._ra8711dacfCond13() {
		__ractx._ra8711dacfThen14()
	}
}
func (__ractx *_ra8711dacfCtx) execute() {
	__ractx._ra8711dacfStep1()
	__ractx._ra8711dacfStep2()
	__ractx._ra8711dacfIf3()
	__ractx._ra8711dacfStep7()
	__ractx._ra8711dacfIf8()
	__ractx._ra8711dacfIf12()
}

var _ra8711dacfReturn = &struct{}{}

type _ra8711dacfLoop struct {
	id        int
	breakLoop bool
}
