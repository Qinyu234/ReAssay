package kernel

import (
	"fmt"
	"reassay/hlc"
	"reassay/world"
)

func (k *K) commitAppliedLocked(m Meta, group, cmd string, pairs []world.Pair) (result1 Receipt, result2 error) {
	__ractx := &_raa85db9c7Ctx{v0: k, v1: m, v2: group, v3: cmd, v4: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_raa85db9c7RecoverReturn(value)
	}()
	defer func() {
		_raa85db9c7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa85db9c7Ctx struct {
	v0     *K
	v1     Meta
	v2     string
	v3     string
	v4     []world.Pair
	t5     Receipt
	t6     error
	v7     hlc.Stamp
	v8     world.Record
	v9     error
	v10    error
	v11    error
	defers []func()
}

func (__ractx *_raa85db9c7Ctx) _raa85db9c7Step1() {
	__ractx.v7 = __ractx.v0.clock.Now()
	__ractx.v8, __ractx.v9 = __ractx.v0.chain.AppendAtomMetaLocked(__ractx.v3,
		__ractx.v1.Call, __ractx.v2, 1, __ractx.v4,
		world.RecordMeta{Actor: string(__ractx.v1.Actor),
			Owner: __ractx.v1.Owner, Stamp: __ractx.v7.String(), TraceID: __ractx.v1.TraceID, SpanID: __ractx.v1.SpanID})
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7Cond3() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7Then4() {
	{
		__ractx.t5, __ractx.t6 = Receipt{}, __ractx.v0.abort(__ractx.v4,
			fmt.Errorf("changes applied but could not be appended to the chain: %w", __ractx.v9))
		panic(_raa85db9c7Return)
	}
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7If2() {
	if __ractx._raa85db9c7Cond3() {
		__ractx._raa85db9c7Then4()
	}
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7Cond6() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7IfInit7() {
	__ractx.v10 = __ractx.v0.clock.Save()
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7Then8() {
	{
		__ractx.t5, __ractx.t6 = Receipt{},
			fmt.Errorf("record appended to the chain, but the clock could not be persisted: %w", __ractx.v10)
		panic(_raa85db9c7Return)
	}
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7If5() {
	__ractx._raa85db9c7IfInit7()
	if __ractx._raa85db9c7Cond6() {
		__ractx._raa85db9c7Then8()
	}
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7Cond10() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7IfInit11() {
	__ractx.v11 = __ractx.v0.chain.End()
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7Then12() {
	{
		__ractx.t5, __ractx.t6 = Receipt{},
			fmt.Errorf("record appended to the chain, but the marker could not be removed: %w", __ractx.v11)
		panic(_raa85db9c7Return)
	}
}
func (__ractx *_raa85db9c7Ctx) _raa85db9c7If9() {
	__ractx._raa85db9c7IfInit11()
	if __ractx._raa85db9c7Cond10() {
		__ractx._raa85db9c7Then12()
	}
}
