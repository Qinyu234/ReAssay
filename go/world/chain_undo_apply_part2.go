package world

import "fmt"

func (__ractx *_raf56e114Ctx) _raf56e114Cond14() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit15() {
	__ractx.v10 = __ractx.v0.Begin(fmt.Sprintf("undo %d", __ractx.v2))
}
func (__ractx *_raf56e114Ctx) _raf56e114Then16() {
	{
		__ractx.t4, __ractx.t5 = Record{}, __ractx.v10
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If13() {
	__ractx._raf56e114IfInit15()
	if __ractx._raf56e114Cond14() {
		__ractx._raf56e114Then16()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Step17() {
	__ractx.v11 = make([]Pair, 0, len(__ractx.v9))
	__ractx.v12 = make([]undoStep, 0, len(__ractx.v9))
}
func (__ractx *_raf56e114Ctx) _raf56e114RangeValue19() {
	__ractx.t22 = __ractx.v9
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond22() bool {
	return __ractx.v14 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit23() {
	__ractx.v14 = __ractx.v13.inverse.Apply(__ractx.v1)
}
func (__ractx *_raf56e114Ctx) _raf56e114Step25() {
	__ractx.v15 = fmt.Errorf("failed to undo %s: %w", __ractx.v13.cmd, __ractx.v14)
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond27() bool {
	return __ractx.v16 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit28() {
	__ractx.v16 = rollbackUndo(__ractx.v1, __ractx.v12)
}
func (__ractx *_raf56e114Ctx) _raf56e114Then29() {
	{
		__ractx.t4, __ractx.t5 = Record{},
			fmt.Errorf("%w; rollback also failed (the world may be left half-way; pe"+"nding.json is kept): %v",
				__ractx.v15, __ractx.v16)
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If26() {
	__ractx._raf56e114IfInit28()
	if __ractx._raf56e114Cond27() {
		__ractx._raf56e114Then29()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond31() bool {
	return __ractx.v17 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit32() {
	__ractx.v17 = __ractx.v0.End()
}
func (__ractx *_raf56e114Ctx) _raf56e114Then33() {
	{
		__ractx.t4, __ractx.t5 = Record{},
			fmt.Errorf("%w; rollback succeeded but the undo marker could not be cleared: %v", __ractx.v15, __ractx.v17)
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If30() {
	__ractx._raf56e114IfInit32()
	if __ractx._raf56e114Cond31() {
		__ractx._raf56e114Then33()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Then24() {
	__ractx._raf56e114Step25()
	__ractx._raf56e114If26()
	__ractx._raf56e114If30()
	{
		__ractx.t4, __ractx.t5 = Record{}, __ractx.v15
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If21() {
	__ractx._raf56e114IfInit23()
	if __ractx._raf56e114Cond22() {
		__ractx._raf56e114Then24()
	}
}
