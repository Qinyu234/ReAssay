package kernel

import (
	"fmt"
	"reassay/world"
)

func (k *K) reconcileLocked(m Meta) (result1 SyncReceipt, result2 error) {
	__ractx := &_raaa02c83dCtx{v0: k, v1: m}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raaa02c83dRecoverReturn(value)
	}()
	defer func() {
		_raaa02c83dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raaa02c83dCtx struct {
	v0     *K
	v1     Meta
	t2     SyncReceipt
	t3     error
	v4     *world.Snapshot
	v5     bool
	v6     error
	v7     *world.Snapshot
	v8     world.Diff
	v9     SyncReceipt
	v10    string
	v11    error
	v12    string
	v13    []world.Pair
	defers []func()
}

func (__ractx *_raaa02c83dCtx) _raaa02c83dStep1() {
	__ractx.v4, _, __ractx.v5, __ractx.v6 = __ractx.v0.world.LoadBaseline()
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen4() {
	{
		__ractx.t2, __ractx.t3 = SyncReceipt{}, fmt.Errorf("read baseline: %w", __ractx.v6)
		panic(_raaa02c83dReturn)
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf2() {
	if __ractx._raaa02c83dCond3() {
		__ractx._raaa02c83dThen4()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond6() bool {
	return !__ractx.v5
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen7() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.createBaselineLocked()
		panic(_raaa02c83dReturn)
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf5() {
	if __ractx._raaa02c83dCond6() {
		__ractx._raaa02c83dThen7()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dStep8() {
	__ractx.v7, __ractx.v6 = __ractx.v0.world.Capture()
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dThen11() {
	{
		__ractx.t2, __ractx.t3 = SyncReceipt{}, __ractx.v6
		panic(_raaa02c83dReturn)
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dIf9() {
	if __ractx._raaa02c83dCond10() {
		__ractx._raaa02c83dThen11()
	}
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dStep12() {
	__ractx.v8 = world.Compare(__ractx.v4, __ractx.v7)
	__ractx.v9 = SyncReceipt{Changed: len(__ractx.v8.Changed),
		Added: len(__ractx.v8.Added), Removed: len(__ractx.v8.Removed)}
	__ractx.v10 = __ractx.v1.Cmd
}
func (__ractx *_raaa02c83dCtx) _raaa02c83dCond14() bool {
	return __ractx.v10 == ""
}
