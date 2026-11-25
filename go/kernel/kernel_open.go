package kernel

import (
	"fmt"
	"reassay/hlc"
	"reassay/world"
)

func Open(root string) (result1 *K, result2 error) {
	__ractx := &_ra99faedafCtx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra99faedafRecoverReturn(value)
	}()
	defer func() {
		_ra99faedafRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra99faedafCtx struct {
	v0     string
	t1     *K
	t2     error
	v3     *world.World
	v4     error
	v5     string
	v6     *world.Chain
	v7     error
	v8     *hlc.Clock
	defers []func()
}

func (__ractx *_ra99faedafCtx) _ra99faedafStep1() {
	__ractx.v3, __ractx.v4 = world.Open(__ractx.v0)
}
func (__ractx *_ra99faedafCtx) _ra99faedafCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra99faedafCtx) _ra99faedafThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("kernel: cannot open world: %w", __ractx.v4)
		panic(_ra99faedafReturn)
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafIf2() {
	if __ractx._ra99faedafCond3() {
		__ractx._ra99faedafThen4()
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafStep5() {
	__ractx.v5 = __ractx.v3.State()
	__ractx.v6, __ractx.v4 = world.OpenChain(__ractx.v5)
}
func (__ractx *_ra99faedafCtx) _ra99faedafCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra99faedafCtx) _ra99faedafThen8() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("kernel: cannot open chain: %w", __ractx.v4)
		panic(_ra99faedafReturn)
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafIf6() {
	if __ractx._ra99faedafCond7() {
		__ractx._ra99faedafThen8()
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra99faedafCtx) _ra99faedafIfInit11() {
	__ractx.v7 = __ractx.v6.Verify()
}
func (__ractx *_ra99faedafCtx) _ra99faedafThen12() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("kernel: chain verification failed, refusing to record: %w", __ractx.v7)
		panic(_ra99faedafReturn)
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafIf9() {
	__ractx._ra99faedafIfInit11()
	if __ractx._ra99faedafCond10() {
		__ractx._ra99faedafThen12()
	}
}
func (__ractx *_ra99faedafCtx) _ra99faedafStep13() {
	__ractx.v8, __ractx.v4 = hlc.Open(__ractx.v5)
}
func (__ractx *_ra99faedafCtx) _ra99faedafCond15() bool {
	return __ractx.v4 != nil
}
