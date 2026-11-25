package filesystem

import (
	"reassay/world"
	"testing"
)

func undoAll(t *testing.T, w *world.World, chain *world.Chain, seed *world.Snapshot) {
	__ractx := &_ra51aaa636Ctx{v0: t, v1: w, v2: chain, v3: seed}
	defer func() {
		value := recover()
		_ra51aaa636RecoverReturn(value)
	}()
	defer func() {
		_ra51aaa636RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra51aaa636Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     *world.Chain
	v3     *world.Snapshot
	v4     []world.Record
	v5     error
	v6     error
	v7     *world.Snapshot
	v8     string
	v9     string
	defers []func()
	t11    map[string]string
}

func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step1() {
	__ractx.v0.Helper()
	__ractx.v4, __ractx.v5 = __ractx.v2.Records()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step5() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Then4() {
	__ractx._ra51aaa636Step5()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636If2() {
	if __ractx._ra51aaa636Cond3() {
		__ractx._ra51aaa636Then4()
	}
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Cond7() bool {
	return len(__ractx.v4) == 0
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step9() {
	__ractx.v0.Fatal("no records to undo")
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Then8() {
	__ractx._ra51aaa636Step9()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636If6() {
	if __ractx._ra51aaa636Cond7() {
		__ractx._ra51aaa636Then8()
	}
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Cond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636IfInit12() {
	_, __ractx.v6 = __ractx.v2.UndoN(__ractx.v1, len(__ractx.v4))
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step14() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v6)
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Then13() {
	__ractx._ra51aaa636Step14()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636If10() {
	__ractx._ra51aaa636IfInit12()
	if __ractx._ra51aaa636Cond11() {
		__ractx._ra51aaa636Then13()
	}
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step15() {
	__ractx.v7, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Cond17() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step19() {
	__ractx.v0.Fatal(__ractx.v5)
}
