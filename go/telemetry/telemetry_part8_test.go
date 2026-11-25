package telemetry

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen93() {
	__ractx._ra6dec83bcStep94()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf91() {
	if __ractx._ra6dec83bcCond92() {
		__ractx._ra6dec83bcThen93()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond96() bool {
	return __ractx.v26 != "/x"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit97() {
	__ractx.v26 = attributeValue(__ractx.v0, __ractx.v18, "http.route")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep99() {
	__ractx.v0.Fatalf("http.route = %q, want /x", __ractx.v26)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen98() {
	__ractx._ra6dec83bcStep99()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf95() {
	__ractx._ra6dec83bcIfInit97()
	if __ractx._ra6dec83bcCond96() {
		__ractx._ra6dec83bcThen98()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond101() bool {
	return __ractx.v27 != "201"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit102() {
	__ractx.v27 = attributeValue(__ractx.v0, __ractx.v18, "http.status_code")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep104() {
	__ractx.v0.Fatalf("http.status_code = %q, want 201", __ractx.v27)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen103() {
	__ractx._ra6dec83bcStep104()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf100() {
	__ractx._ra6dec83bcIfInit102()
	if __ractx._ra6dec83bcCond101() {
		__ractx._ra6dec83bcThen103()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond106() bool {
	return __ractx.v28 != "true"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit107() {
	__ractx.v28 = attributeValue(__ractx.v0, __ractx.v18, "ok")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep109() {
	__ractx.v0.Fatalf("ok = %q, want true", __ractx.v28)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen108() {
	__ractx._ra6dec83bcStep109()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf105() {
	__ractx._ra6dec83bcIfInit107()
	if __ractx._ra6dec83bcCond106() {
		__ractx._ra6dec83bcThen108()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond111() bool {
	return __ractx.v29 != "STATUS_CODE_OK"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit112() {
	__ractx.v29 = statusCode(__ractx.v0, __ractx.v18)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep114() {
	__ractx.v0.Fatalf("status.code = %q, want STATUS_CODE_OK", __ractx.v29)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen113() {
	__ractx._ra6dec83bcStep114()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf110() {
	__ractx._ra6dec83bcIfInit112()
	if __ractx._ra6dec83bcCond111() {
		__ractx._ra6dec83bcThen113()
	}
}
