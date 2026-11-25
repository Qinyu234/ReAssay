package world

func (__ractx *_raa415542dCtx) _raa415542dCond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa415542dCtx) _raa415542dStep21() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_raa415542dCtx) _raa415542dThen20() {
	__ractx._raa415542dStep21()
}
func (__ractx *_raa415542dCtx) _raa415542dIf18() {
	if __ractx._raa415542dCond19() {
		__ractx._raa415542dThen20()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dCond23() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raa415542dCtx) _raa415542dIfInit24() {
	_, __ractx.v9 = __ractx.v2.Append("write "+__ractx.v6, []Pair{__ractx.v7})
}
func (__ractx *_raa415542dCtx) _raa415542dStep26() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_raa415542dCtx) _raa415542dThen25() {
	__ractx._raa415542dStep26()
}
func (__ractx *_raa415542dCtx) _raa415542dIf22() {
	__ractx._raa415542dIfInit24()
	if __ractx._raa415542dCond23() {
		__ractx._raa415542dThen25()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dLoop16() {
	__ractx._raa415542dStep17()
	__ractx._raa415542dIf18()
	__ractx._raa415542dIf22()
}
func (__ractx *_raa415542dCtx) _raa415542dRange14() {
	__ractx._raa415542dRangeValue15()
	for _, __ractx.v6 = range __ractx.t15 {
		if _raa415542dRunLoop(2, func() {
			__ractx._raa415542dLoop16()
		}) {
			return
		}
	}
}
func (__ractx *_raa415542dCtx) _raa415542dCond28() bool {
	return __ractx.v10 != nil
}
func (__ractx *_raa415542dCtx) _raa415542dIfInit29() {
	__ractx.v10 = __ractx.v2.Verify()
}
func (__ractx *_raa415542dCtx) _raa415542dStep31() {
	__ractx.v0.Fatalf("setup chain should verify: %v", __ractx.v10)
}
func (__ractx *_raa415542dCtx) _raa415542dThen30() {
	__ractx._raa415542dStep31()
}
func (__ractx *_raa415542dCtx) _raa415542dIf27() {
	__ractx._raa415542dIfInit29()
	if __ractx._raa415542dCond28() {
		__ractx._raa415542dThen30()
	}
}
func (__ractx *_raa415542dCtx) _raa415542dStep32() {
	__ractx.v11, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_raa415542dCtx) _raa415542dCond34() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa415542dCtx) _raa415542dStep36() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raa415542dCtx) _raa415542dThen35() {
	__ractx._raa415542dStep36()
}
func (__ractx *_raa415542dCtx) _raa415542dIf33() {
	if __ractx._raa415542dCond34() {
		__ractx._raa415542dThen35()
	}
}
