package telemetry

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep48() {
	__ractx.v13.End()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond50() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit51() {
	__ractx.v16 = __ractx.v2.Close()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep53() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v16)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen52() {
	__ractx._ra6dec83bcStep53()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf49() {
	__ractx._ra6dec83bcIfInit51()
	if __ractx._ra6dec83bcCond50() {
		__ractx._ra6dec83bcThen52()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep54() {
	__ractx.v17 = readLines(__ractx.v0, __ractx.v2.Path())
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond56() bool {
	return len(__ractx.v17) != 1
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep58() {
	__ractx.v0.Fatalf("trace line count = %d, want 1", len(__ractx.v17))
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen57() {
	__ractx._ra6dec83bcStep58()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf55() {
	if __ractx._ra6dec83bcCond56() {
		__ractx._ra6dec83bcThen57()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep59() {
	__ractx.v18 = decodeLine(__ractx.v0, __ractx.v17[0])
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond61() bool {
	return __ractx.v19 != __ractx.v14
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit62() {
	__ractx.v19 = stringField(__ractx.v0, __ractx.v18, "traceId")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep64() {
	__ractx.v0.Fatalf("traceId = %q, want %q", __ractx.v19, __ractx.v14)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen63() {
	__ractx._ra6dec83bcStep64()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf60() {
	__ractx._ra6dec83bcIfInit62()
	if __ractx._ra6dec83bcCond61() {
		__ractx._ra6dec83bcThen63()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond66() bool {
	return __ractx.v20 != __ractx.v15
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit67() {
	__ractx.v20 = stringField(__ractx.v0, __ractx.v18, "spanId")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep69() {
	__ractx.v0.Fatalf("spanId = %q, want %q", __ractx.v20, __ractx.v15)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen68() {
	__ractx._ra6dec83bcStep69()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf65() {
	__ractx._ra6dec83bcIfInit67()
	if __ractx._ra6dec83bcCond66() {
		__ractx._ra6dec83bcThen68()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond71() bool {
	return __ractx.v21
}
