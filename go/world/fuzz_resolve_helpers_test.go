package world_test

import (
	"os"
	"path/filepath"
	"reassay/world"
	"testing"
)

func newFuzzResolveWorld(f *testing.F) (result1 *world.World) {
	__ractx := &_raf097adaeCtx{v0: f}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf097adaeRecoverReturn(value)
	}()
	defer func() {
		_raf097adaeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf097adaeCtx struct {
	v0     *testing.F
	t1     *world.World
	v2     string
	v3     string
	v4     error
	v5     *world.World
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_raf097adaeCtx) _raf097adaeStep1() {
	__ractx.v2 = __ractx.v0.TempDir()
	__ractx.v3 = filepath.Join(__ractx.v2, "outside.txt")
}
func (__ractx *_raf097adaeCtx) _raf097adaeCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raf097adaeCtx) _raf097adaeIfInit4() {
	__ractx.v4 = os.WriteFile(__ractx.v3, []byte("OUTSIDE-SENTINEL"), 0o644)
}
func (__ractx *_raf097adaeCtx) _raf097adaeStep6() {
	__ractx.v0.Fatalf("write outside sentinel: %v", __ractx.v4)
}
func (__ractx *_raf097adaeCtx) _raf097adaeThen5() {
	__ractx._raf097adaeStep6()
}
func (__ractx *_raf097adaeCtx) _raf097adaeIf2() {
	__ractx._raf097adaeIfInit4()
	if __ractx._raf097adaeCond3() {
		__ractx._raf097adaeThen5()
	}
}
func (__ractx *_raf097adaeCtx) _raf097adaeStep7() {
	__ractx.v5, __ractx.v6 = world.Open(filepath.Join(__ractx.v2, "world"))
}
func (__ractx *_raf097adaeCtx) _raf097adaeCond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf097adaeCtx) _raf097adaeStep11() {
	__ractx.v0.Fatalf("open world: %v", __ractx.v6)
}
func (__ractx *_raf097adaeCtx) _raf097adaeThen10() {
	__ractx._raf097adaeStep11()
}
func (__ractx *_raf097adaeCtx) _raf097adaeIf8() {
	if __ractx._raf097adaeCond9() {
		__ractx._raf097adaeThen10()
	}
}
func (__ractx *_raf097adaeCtx) _raf097adaeCond13() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf097adaeCtx) _raf097adaeIfInit14() {
	__ractx.v7 = __ractx.v5.WriteBytes("known.txt", []byte("INSIDE-KNOWN"))
}
func (__ractx *_raf097adaeCtx) _raf097adaeStep16() {
	__ractx.v0.Fatalf("write known file: %v", __ractx.v7)
}
func (__ractx *_raf097adaeCtx) _raf097adaeThen15() {
	__ractx._raf097adaeStep16()
}
func (__ractx *_raf097adaeCtx) _raf097adaeIf12() {
	__ractx._raf097adaeIfInit14()
	if __ractx._raf097adaeCond13() {
		__ractx._raf097adaeThen15()
	}
}
