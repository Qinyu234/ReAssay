package kernel

import (
	"fmt"
	"reassay/world"
)

func (k *K) applyOpsLocked(ops []world.Op) (result1 []world.Pair, result2 error) {
	__ractx := &_raf24968fbCtx{v0: k, v1: ops}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raf24968fbRecoverReturn(value)
	}()
	defer func() {
		_raf24968fbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf24968fbCtx struct {
	v0     *K
	v1     []world.Op
	t2     []world.Pair
	t3     error
	v4     []world.Pair
	v5     int
	v6     world.Op
	v7     world.Op
	v8     error
	v9     error
	defers []func()
	t11    []world.Op
}

func (__ractx *_raf24968fbCtx) _raf24968fbStep1() {
	__ractx.v4 = make([]world.Pair, 0, len(__ractx.v1))
}
func (__ractx *_raf24968fbCtx) _raf24968fbRangeValue3() {
	__ractx.t11 = __ractx.v1
}
func (__ractx *_raf24968fbCtx) _raf24968fbStep5() {
	__ractx.v7, __ractx.v8 = __ractx.v6.Inverse(__ractx.v0.world)
}
func (__ractx *_raf24968fbCtx) _raf24968fbCond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raf24968fbCtx) _raf24968fbThen8() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v0.abort(__ractx.v4,
			fmt.Errorf("item %d (%s): cannot compute the inverse: %w", __ractx.v5+1, __ractx.v6.Kind, __ractx.v8))
		panic(_raf24968fbReturn)
	}
}
func (__ractx *_raf24968fbCtx) _raf24968fbIf6() {
	if __ractx._raf24968fbCond7() {
		__ractx._raf24968fbThen8()
	}
}
func (__ractx *_raf24968fbCtx) _raf24968fbCond10() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raf24968fbCtx) _raf24968fbIfInit11() {
	__ractx.v9 = __ractx.v6.Apply(__ractx.v0.world)
}
func (__ractx *_raf24968fbCtx) _raf24968fbThen12() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v0.abort(__ractx.v4,
			fmt.Errorf("item %d (%s) failed: %w", __ractx.v5+1, __ractx.v6.Kind, __ractx.v9))
		panic(_raf24968fbReturn)
	}
}
func (__ractx *_raf24968fbCtx) _raf24968fbIf9() {
	__ractx._raf24968fbIfInit11()
	if __ractx._raf24968fbCond10() {
		__ractx._raf24968fbThen12()
	}
}
func (__ractx *_raf24968fbCtx) _raf24968fbStep13() {
	__ractx.v4 = append(__ractx.v4, world.Pair{Forward: __ractx.v6, Inverse: __ractx.v7})
}
func (__ractx *_raf24968fbCtx) _raf24968fbLoop4() {
	__ractx._raf24968fbStep5()
	__ractx._raf24968fbIf6()
	__ractx._raf24968fbIf9()
	__ractx._raf24968fbStep13()
}
func (__ractx *_raf24968fbCtx) _raf24968fbRange2() {
	__ractx._raf24968fbRangeValue3()
	for __ractx.v5, __ractx.v6 = range __ractx.t11 {
		if _raf24968fbRunLoop(1, func() {
			__ractx._raf24968fbLoop4()
		}) {
			return
		}
	}
}
