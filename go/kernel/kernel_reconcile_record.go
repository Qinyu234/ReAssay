package kernel

import (
	"fmt"
	"reassay/hlc"
	"reassay/world"
)

func (k *K) recordReconcileLocked(m Meta, group string,
	after *world.Snapshot, pairs []world.Pair, out SyncReceipt) (result1 SyncReceipt, result2 error) {
	__ractx := &_ra36e7f7c0Ctx{v0: k, v1: m, v2: group, v3: after, v4: pairs, v5: out}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		_ra36e7f7c0RecoverReturn(value)
	}()
	defer func() {
		_ra36e7f7c0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra36e7f7c0Ctx struct {
	v0     *K
	v1     Meta
	v2     string
	v3     *world.Snapshot
	v4     []world.Pair
	v5     SyncReceipt
	t6     SyncReceipt
	t7     error
	v8     string
	v9     error
	v10    hlc.Stamp
	v11    world.Record
	v12    error
	v13    error
	v14    error
	v15    int64
	defers []func()
}

func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step1() {
	__ractx.v8 = __ractx.v1.Cmd
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Cond3() bool {
	return __ractx.v8 == ""
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step5() {
	__ractx.v8 = fmt.Sprintf("reconcile: %d paths (human/IDE)", len(__ractx.v4))
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Then4() {
	__ractx._ra36e7f7c0Step5()
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0If2() {
	if __ractx._ra36e7f7c0Cond3() {
		__ractx._ra36e7f7c0Then4()
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Cond7() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0IfInit8() {
	__ractx.v9 = __ractx.v0.chain.Begin(__ractx.v8)
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Then9() {
	{
		__ractx.t6, __ractx.t7 = __ractx.v5, __ractx.v9
		panic(_ra36e7f7c0Return)
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0If6() {
	__ractx._ra36e7f7c0IfInit8()
	if __ractx._ra36e7f7c0Cond7() {
		__ractx._ra36e7f7c0Then9()
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Step10() {
	__ractx.v10 = __ractx.v0.clock.Now()
	__ractx.v11, __ractx.v12 = __ractx.v0.chain.AppendAtomMetaLocked(__ractx.v8,
		__ractx.v1.Call, __ractx.v2, 1, __ractx.v4,
		world.RecordMeta{Actor: string(__ractx.v1.Actor),
			Owner: __ractx.v1.Owner, Stamp: __ractx.v10.String(), TraceID: __ractx.v1.TraceID, SpanID: __ractx.v1.SpanID})
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Cond12() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0Then13() {
	{
		__ractx.t6, __ractx.t7 = __ractx.v5,
			fmt.Errorf("could not append the reconciliation record to the chain: %w", __ractx.v12)
		panic(_ra36e7f7c0Return)
	}
}
func (__ractx *_ra36e7f7c0Ctx) _ra36e7f7c0If11() {
	if __ractx._ra36e7f7c0Cond12() {
		__ractx._ra36e7f7c0Then13()
	}
}
