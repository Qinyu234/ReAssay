package world

import "fmt"

func (__ractx *_raf56e114Ctx) _raf56e114Step34() {
	__ractx.v12 = append(__ractx.v12, __ractx.v13)
	__ractx.v11 = append(__ractx.v11, Pair{Forward: __ractx.v13.inverse, Inverse: __ractx.v13.forward})
}
func (__ractx *_raf56e114Ctx) _raf56e114Loop20() {
	__ractx._raf56e114If21()
	__ractx._raf56e114Step34()
}
func (__ractx *_raf56e114Ctx) _raf56e114Range18() {
	__ractx._raf56e114RangeValue19()
	for _, __ractx.v13 = range __ractx.t22 {
		if _raf56e114RunLoop(1, func() {
			__ractx._raf56e114Loop20()
		}) {
			return
		}
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Step35() {
	__ractx.v18, __ractx.v7 = __ractx.v0.appendRecordLocked(fmt.Sprintf("undo %d",
		__ractx.v2), "", "", 0, KindUndo, __ractx.v3, __ractx.v11)
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond37() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond40() bool {
	return __ractx.v19 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit41() {
	__ractx.v19 = rollbackUndo(__ractx.v1, __ractx.v12)
}
func (__ractx *_raf56e114Ctx) _raf56e114Then42() {
	{
		__ractx.t4, __ractx.t5 = Record{},
			fmt.Errorf("%w; rollback also failed (the world may be left half-way; pe"+"nding.json is kept): %v",
				__ractx.v7, __ractx.v19)
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If39() {
	__ractx._raf56e114IfInit41()
	if __ractx._raf56e114Cond40() {
		__ractx._raf56e114Then42()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Cond44() bool {
	return __ractx.v20 != nil
}
func (__ractx *_raf56e114Ctx) _raf56e114IfInit45() {
	__ractx.v20 = __ractx.v0.End()
}
func (__ractx *_raf56e114Ctx) _raf56e114Then46() {
	{
		__ractx.t4, __ractx.t5 = Record{},
			fmt.Errorf("%w; rollback succeeded but the undo marker could not be cleared: %v", __ractx.v7, __ractx.v20)
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If43() {
	__ractx._raf56e114IfInit45()
	if __ractx._raf56e114Cond44() {
		__ractx._raf56e114Then46()
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114Then38() {
	__ractx._raf56e114If39()
	__ractx._raf56e114If43()
	{
		__ractx.t4, __ractx.t5 = Record{}, __ractx.v7
		panic(_raf56e114Return)
	}
}
func (__ractx *_raf56e114Ctx) _raf56e114If36() {
	if __ractx._raf56e114Cond37() {
		__ractx._raf56e114Then38()
	}
}
func (__ractx *_raf56e114Ctx) execute() {
	__ractx._raf56e114Step1()
	__ractx._raf56e114If2()
	__ractx._raf56e114If5()
	__ractx._raf56e114If8()
	__ractx._raf56e114Step12()
	__ractx._raf56e114If13()
	__ractx._raf56e114Step17()
	__ractx._raf56e114Range18()
	__ractx._raf56e114Step35()
	__ractx._raf56e114If36()
	{
		__ractx.t4, __ractx.t5 = __ractx.v18, __ractx.v0.End()
		panic(_raf56e114Return)
	}
}
