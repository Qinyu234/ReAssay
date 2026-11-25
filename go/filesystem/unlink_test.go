package filesystem

import (
	"reassay/world"
	"testing"
)

func TestUndoCreatedFileKeepsHiddenPreImage(t *testing.T) {
	__ractx := &_rae75501ccCtx{v0: t}
	defer func() {
		value := recover()
		_rae75501ccRecoverReturn(value)
	}()
	defer func() {
		_rae75501ccRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae75501ccCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     error
	v5     []byte
	v6     error
	defers []func()
}

func (__ractx *_rae75501ccCtx) _rae75501ccStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, map[string]string{"p": "original\n"})
	runScript(__ractx.v0, __ractx.v1, "rm p")
	runScript(__ractx.v0, __ractx.v1, "echo NEW > p")
}
func (__ractx *_rae75501ccCtx) _rae75501ccCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rae75501ccCtx) _rae75501ccIfInit4() {
	_, __ractx.v4 = __ractx.v3.UndoN(__ractx.v2, 2)
}
func (__ractx *_rae75501ccCtx) _rae75501ccStep6() {
	__ractx.v0.Fatalf("undo two steps: %v", __ractx.v4)
}
func (__ractx *_rae75501ccCtx) _rae75501ccThen5() {
	__ractx._rae75501ccStep6()
}
func (__ractx *_rae75501ccCtx) _rae75501ccIf2() {
	__ractx._rae75501ccIfInit4()
	if __ractx._rae75501ccCond3() {
		__ractx._rae75501ccThen5()
	}
}
func (__ractx *_rae75501ccCtx) _rae75501ccStep7() {
	__ractx.v5, __ractx.v6 = __ractx.v2.ReadBytes("p")
}
func (__ractx *_rae75501ccCtx) _rae75501ccCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae75501ccCtx) _rae75501ccStep11() {
	__ractx.v0.Fatalf("cannot read p after undo: %v", __ractx.v6)
}
func (__ractx *_rae75501ccCtx) _rae75501ccThen10() {
	__ractx._rae75501ccStep11()
}
func (__ractx *_rae75501ccCtx) _rae75501ccIf8() {
	if __ractx._rae75501ccCond9() {
		__ractx._rae75501ccThen10()
	}
}
func (__ractx *_rae75501ccCtx) _rae75501ccCond13() bool {
	return string(__ractx.v5) != "original\n"
}
func (__ractx *_rae75501ccCtx) _rae75501ccStep15() {
	__ractx.v0.Fatalf("content is wrong after undo: %q, should be %q (the hidden pr"+"eimage was clobbered)",
		__ractx.v5, "original\n")
}
func (__ractx *_rae75501ccCtx) _rae75501ccThen14() {
	__ractx._rae75501ccStep15()
}
func (__ractx *_rae75501ccCtx) _rae75501ccIf12() {
	if __ractx._rae75501ccCond13() {
		__ractx._rae75501ccThen14()
	}
}
func (__ractx *_rae75501ccCtx) execute() {
	__ractx._rae75501ccStep1()
	__ractx._rae75501ccIf2()
	__ractx._rae75501ccStep7()
	__ractx._rae75501ccIf8()
	__ractx._rae75501ccIf12()
}

var _rae75501ccReturn = &struct{}{}
