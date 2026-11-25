package telemetry

import "strconv"

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit72() {
	_, __ractx.v21 = __ractx.v18["parentSpanId"]
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep74() {
	__ractx.v0.Fatalf("the root span should not carry parentSpanId: %v", __ractx.v18["parentSpanId"])
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen73() {
	__ractx._ra6dec83bcStep74()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf70() {
	__ractx._ra6dec83bcIfInit72()
	if __ractx._ra6dec83bcCond71() {
		__ractx._ra6dec83bcThen73()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond76() bool {
	return __ractx.v22 != "root"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit77() {
	__ractx.v22 = stringField(__ractx.v0, __ractx.v18, "name")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep79() {
	__ractx.v0.Fatalf("name = %q, want root", __ractx.v22)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen78() {
	__ractx._ra6dec83bcStep79()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf75() {
	__ractx._ra6dec83bcIfInit77()
	if __ractx._ra6dec83bcCond76() {
		__ractx._ra6dec83bcThen78()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond81() bool {
	return __ractx.v23 != "SPAN_KIND_SERVER"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit82() {
	__ractx.v23 = stringField(__ractx.v0, __ractx.v18, "kind")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep84() {
	__ractx.v0.Fatalf("kind = %q, want SPAN_KIND_SERVER", __ractx.v23)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen83() {
	__ractx._ra6dec83bcStep84()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf80() {
	__ractx._ra6dec83bcIfInit82()
	if __ractx._ra6dec83bcCond81() {
		__ractx._ra6dec83bcThen83()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep85() {
	__ractx.v24, __ractx.v3 = strconv.ParseInt(stringField(__ractx.v0, __ractx.v18, "startTimeUnixNano"), 10, 64)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond87() bool {
	return __ractx.v3 != nil || __ractx.v24 <= 0
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep89() {
	__ractx.v0.Fatalf("startTimeUnixNano is invalid: %v %v", __ractx.v18["startTimeUnixNano"], __ractx.v3)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen88() {
	__ractx._ra6dec83bcStep89()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf86() {
	if __ractx._ra6dec83bcCond87() {
		__ractx._ra6dec83bcThen88()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep90() {
	__ractx.v25, __ractx.v3 = strconv.ParseInt(stringField(__ractx.v0, __ractx.v18, "endTimeUnixNano"), 10, 64)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond92() bool {
	return __ractx.v3 != nil || __ractx.v25 < __ractx.v24
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep94() {
	__ractx.v0.Fatalf("endTimeUnixNano is invalid: %v %v", __ractx.v18["endTimeUnixNano"], __ractx.v3)
}
