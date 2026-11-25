package filesystem

import (
	"reassay/bash"
	"reassay/world"
	"testing"
)

func testMount() bash.Mount {
	return bash.Mount{Owner: "alice", Project: "proj"}
}
func newManager(t *testing.T, files map[string]string) (result1 *Manager, result2 *world.World, result3 *world.Chain) {
	__ractx := &_ra988f4bbfCtx{v0: t, v1: files}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra988f4bbfRecoverReturn(value)
	}()
	defer func() {
		_ra988f4bbfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra988f4bbfCtx struct {
	v0     *testing.T
	v1     map[string]string
	t2     *Manager
	t3     *world.World
	t4     *world.Chain
	v5     *world.World
	v6     error
	v7     string
	v8     string
	v9     error
	v10    *world.Chain
	v11    *Manager
	defers []func()
	t13    map[string]string
}

func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep1() {
	__ractx.v0.Helper()
	__ractx.v5, __ractx.v6 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfCond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep5() {
	__ractx.v0.Fatalf("open world: %v", __ractx.v6)
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfThen4() {
	__ractx._ra988f4bbfStep5()
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfIf2() {
	if __ractx._ra988f4bbfCond3() {
		__ractx._ra988f4bbfThen4()
	}
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfRangeValue7() {
	__ractx.t13 = __ractx.v1
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfCond10() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfIfInit11() {
	__ractx.v9 = __ractx.v5.WriteBytes(__ractx.v7, []byte(__ractx.v8))
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep13() {
	__ractx.v0.Fatalf("seed %s: %v", __ractx.v7, __ractx.v9)
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfThen12() {
	__ractx._ra988f4bbfStep13()
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfIf9() {
	__ractx._ra988f4bbfIfInit11()
	if __ractx._ra988f4bbfCond10() {
		__ractx._ra988f4bbfThen12()
	}
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfLoop8() {
	__ractx._ra988f4bbfIf9()
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfRange6() {
	__ractx._ra988f4bbfRangeValue7()
	for __ractx.v7, __ractx.v8 = range __ractx.t13 {
		if _ra988f4bbfRunLoop(1, func() {
			__ractx._ra988f4bbfLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra988f4bbfCtx) _ra988f4bbfStep14() {
	__ractx.v10, __ractx.v6 = world.OpenChain(__ractx.v5.State())
}
