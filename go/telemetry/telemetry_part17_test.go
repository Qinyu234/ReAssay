package telemetry

func (__ractx *_ra4cba08beCtx) _ra4cba08beStep47() {
	__ractx.v0.Fatalf("B is missing the b.http span: %v", __ractx.v12)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen46() {
	__ractx._ra4cba08beStep47()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf44() {
	if __ractx._ra4cba08beCond45() {
		__ractx._ra4cba08beThen46()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep48() {
	__ractx.v16 = stringField(__ractx.v0, __ractx.v13, "traceId")
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep49() {
	__ractx.v17 = stringField(__ractx.v0, __ractx.v13, "spanId")
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond51() bool {
	return __ractx.v18 != __ractx.v16
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIfInit52() {
	__ractx.v18 = stringField(__ractx.v0, __ractx.v15, "traceId")
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep54() {
	__ractx.v0.Fatalf("B traceId = %q, want %q", __ractx.v18, __ractx.v16)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen53() {
	__ractx._ra4cba08beStep54()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf50() {
	__ractx._ra4cba08beIfInit52()
	if __ractx._ra4cba08beCond51() {
		__ractx._ra4cba08beThen53()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond56() bool {
	return __ractx.v19 != __ractx.v17
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIfInit57() {
	__ractx.v19 = stringField(__ractx.v0, __ractx.v15, "parentSpanId")
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep59() {
	__ractx.v0.Fatalf("B parentSpanId = %q, want %q", __ractx.v19, __ractx.v17)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen58() {
	__ractx._ra4cba08beStep59()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf55() {
	__ractx._ra4cba08beIfInit57()
	if __ractx._ra4cba08beCond56() {
		__ractx._ra4cba08beThen58()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beRangeValue61() {
	__ractx.t23 = __ractx.v11
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beCond64() bool {
	return __ractx.v21 != __ractx.v16
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIfInit65() {
	__ractx.v21 = stringField(__ractx.v0, __ractx.v20, "traceId")
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beStep67() {
	__ractx.v0.Fatalf("traceId of span %q in A = %q, want %q", __ractx.v20["name"], __ractx.v21, __ractx.v16)
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beThen66() {
	__ractx._ra4cba08beStep67()
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beIf63() {
	__ractx._ra4cba08beIfInit65()
	if __ractx._ra4cba08beCond64() {
		__ractx._ra4cba08beThen66()
	}
}
func (__ractx *_ra4cba08beCtx) _ra4cba08beLoop62() {
	__ractx._ra4cba08beIf63()
}
