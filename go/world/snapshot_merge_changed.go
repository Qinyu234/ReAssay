package world

import "fmt"

func mergeChanged(w *World, before *Snapshot, changed []string, pairs *[]Pair) (result1 error) {
	__ractx := &_ra87d46dcCtx{v0: w, v1: before, v2: changed, v3: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra87d46dcRecoverReturn(value)
	}()
	defer func() {
		_ra87d46dcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra87d46dcCtx struct {
	v0     *World
	v1     *Snapshot
	v2     []string
	v3     *[]Pair
	t4     error
	v5     string
	v6     []byte
	v7     bool
	v8     error
	v9     []byte
	v10    uint64
	v11    uint64
	v12    []byte
	v13    Op
	v14    Op
	defers []func()
	t16    []string
}

func (__ractx *_ra87d46dcCtx) _ra87d46dcRangeValue2() {
	__ractx.t16 = __ractx.v2
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcStep4() {
	__ractx.v6, __ractx.v7, __ractx.v8 = __ractx.v0.PriorBytes(__ractx.v1, __ractx.v5)
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcCond6() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcThen7() {
	{
		__ractx.t4 = __ractx.v8
		panic(_ra87d46dcReturn)
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcIf5() {
	if __ractx._ra87d46dcCond6() {
		__ractx._ra87d46dcThen7()
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcCond9() bool {
	return !__ractx.v7
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcThen10() {
	{
		__ractx.t4 = fmt.Errorf("external program changed %s but the pre-run snapshot has no "+
			"bytes for it; refusing to record", __ractx.v5)
		panic(_ra87d46dcReturn)
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcIf8() {
	if __ractx._ra87d46dcCond9() {
		__ractx._ra87d46dcThen10()
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcStep11() {
	__ractx.v9, __ractx.v8 = __ractx.v0.ReadBytes(__ractx.v5)
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcCond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcThen14() {
	{
		__ractx.t4 = fmt.Errorf("external program changed %s but it cannot be read; refusing to record: %w",
			__ractx.v5, __ractx.v8)
		panic(_ra87d46dcReturn)
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcIf12() {
	if __ractx._ra87d46dcCond13() {
		__ractx._ra87d46dcThen14()
	}
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcStep15() {
	__ractx.v10, __ractx.v11, __ractx.v12, __ractx.v7 = minimalSplice(__ractx.v6, __ractx.v9)
}
func (__ractx *_ra87d46dcCtx) _ra87d46dcCond17() bool {
	return !__ractx.v7
}
