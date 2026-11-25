package world

import "fmt"

func (c *Chain) undoNLocked(w *World, count int, meta RecordMeta) (result1 Record, result2 error) {
	__ractx := &_raf56e114Ctx{v0: c, v1: w, v2: count, v3: meta}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_raf56e114RecoverReturn(value)
	}()
	defer func() {
		_raf56e114RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf56e114Ctx struct {
	v0     *Chain
	v1     *World
	v2     int
	v3     RecordMeta
	t4     Record
	t5     error
	v6     []Record
	v7     error
	v8     error
	v9     []undoStep
	v10    error
	v11    []Pair
	v12    []undoStep
	v13    undoStep
	v14    error
	v15    error
	v16    error
	v17    error
	v18    Record
	v19    error
	v20    error
	defers []func()
	t22    []undoStep
}

func (__ractx *_raf56e114Ctx) _raf56e114Step1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.records(true)
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114Then4() {
	{
		__ractx.t4, __ractx.t5 = Record{}, __ractx.v7
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If2() {
	if __ractx._raf56e114Cond3() {
		__ractx._raf56e114Then4()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond6() bool {
	return __ractx.v2 <= 0 || __ractx.v2 > len(__ractx.v6)
}
func (__ractx *_raf56e114Ctx) _raf56e114Then7() {
	{
		__ractx.t4, __ractx.t5 = Record{}, fmt.Errorf("can only undo 1 to %d records, got %d", len(__ractx.v6), __ractx.v2)
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If5() {
	if __ractx._raf56e114Cond6() {
		__ractx._raf56e114Then7()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond9() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit10() {
	__ractx.v8 = verifyRecords(__ractx.v6)
}
func (__ractx *_raf56e114Ctx) _raf56e114Then11() {
	{
		__ractx.t4, __ractx.t5 = Record{}, fmt.Errorf("chain verification failed; refusing to undo: %w", __ractx.v8)
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If8() {
	__ractx._raf56e114IfInit10()
	if __ractx._raf56e114Cond9() {
		__ractx._raf56e114Then11()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Step12() {
	__ractx.v9 = collectUndoSteps(__ractx.v6[len(__ractx.v6)-__ractx.v2:], __ractx.v2)
}
