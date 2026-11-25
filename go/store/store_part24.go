package store

func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aIf9() {
	if __ractx._ra6d9fe11aCond10() {
		__ractx._ra6d9fe11aThen11()
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aStep12() {
	__ractx.v5 = append(__ractx.v5, __ractx.v6)
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aLoop7() {
	__ractx._ra6d9fe11aStep8()
	__ractx._ra6d9fe11aIf9()
	__ractx._ra6d9fe11aStep12()
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aFor5() {
	for __ractx._ra6d9fe11aCond6() {
		if _ra6d9fe11aRunLoop(1, func() {
			__ractx._ra6d9fe11aLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aCond14() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aIfInit15() {
	__ractx.v8 = __ractx.v3.Err()
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aThen16() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_ra6d9fe11aReturn)
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aIf13() {
	__ractx._ra6d9fe11aIfInit15()
	if __ractx._ra6d9fe11aCond14() {
		__ractx._ra6d9fe11aThen16()
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aRangeValue18() {
	__ractx.t12 = __ractx.v5
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aCond21() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aIfInit22() {
	__ractx.v10 = __ractx.v0.loadEvents(__ractx.v9)
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aThen23() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v10
		panic(_ra6d9fe11aReturn)
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aIf20() {
	__ractx._ra6d9fe11aIfInit22()
	if __ractx._ra6d9fe11aCond21() {
		__ractx._ra6d9fe11aThen23()
	}
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aLoop19() {
	__ractx._ra6d9fe11aIf20()
}
func (__ractx *_ra6d9fe11aCtx) _ra6d9fe11aRange17() {
	__ractx._ra6d9fe11aRangeValue18()
	for _, __ractx.v9 = range __ractx.t12 {
		if _ra6d9fe11aRunLoop(2, func() {
			__ractx._ra6d9fe11aLoop19()
		}) {
			return
		}
	}
}
