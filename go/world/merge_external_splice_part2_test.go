package world

func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf13() {
	__ractx._raf09c6dcaIfInit15()
	if __ractx._raf09c6dcaCond14() {
		__ractx._raf09c6dcaThen16()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep18() {
	__ractx.v8, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond20() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep22() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen21() {
	__ractx._raf09c6dcaStep22()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf19() {
	if __ractx._raf09c6dcaCond20() {
		__ractx._raf09c6dcaThen21()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep23() {
	__ractx.v9, __ractx.v5 = __ractx.v1.MergeExternal(__ractx.v4, __ractx.v8)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond25() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep27() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen26() {
	__ractx._raf09c6dcaStep27()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf24() {
	if __ractx._raf09c6dcaCond25() {
		__ractx._raf09c6dcaThen26()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond29() bool {
	return len(__ractx.v9) != 1
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep31() {
	__ractx.v0.Fatalf("pairs = %d, want 1", len(__ractx.v9))
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen30() {
	__ractx._raf09c6dcaStep31()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf28() {
	if __ractx._raf09c6dcaCond29() {
		__ractx._raf09c6dcaThen30()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep32() {
	__ractx.v10 = __ractx.v9[0].Forward
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond34() bool {
	return __ractx.v10.Kind != KindSplice
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep36() {
	__ractx.v0.Fatalf("forward = %+v, want a splice", __ractx.v10)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen35() {
	__ractx._raf09c6dcaStep36()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf33() {
	if __ractx._raf09c6dcaCond34() {
		__ractx._raf09c6dcaThen35()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond38() bool {
	return len(__ractx.v10.Content) > 2 || __ractx.v10.Drop > 2
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep40() {
	__ractx.v0.Fatalf("slice is not small enough: content=%q drop=%d", __ractx.v10.Content, __ractx.v10.Drop)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen39() {
	__ractx._raf09c6dcaStep40()
}
