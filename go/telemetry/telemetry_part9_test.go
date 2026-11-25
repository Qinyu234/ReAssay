package telemetry

import "strconv"

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep115() {
	__ractx.v30, __ractx.v31 = __ractx.v18["events"].([]any)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond117() bool {
	return !__ractx.v31 || len(__ractx.v30) != 1
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep119() {
	__ractx.v0.Fatalf("events is invalid: %v", __ractx.v18["events"])
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen118() {
	__ractx._ra6dec83bcStep119()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf116() {
	if __ractx._ra6dec83bcCond117() {
		__ractx._ra6dec83bcThen118()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep120() {
	__ractx.v32, __ractx.v31 = __ractx.v30[0].(map[string]any)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond122() bool {
	return !__ractx.v31
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep124() {
	__ractx.v0.Fatalf("event is invalid: %v", __ractx.v30[0])
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen123() {
	__ractx._ra6dec83bcStep124()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf121() {
	if __ractx._ra6dec83bcCond122() {
		__ractx._ra6dec83bcThen123()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond126() bool {
	return __ractx.v33 != "cache.hit"
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit127() {
	__ractx.v33 = stringField(__ractx.v0, __ractx.v32, "name")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep129() {
	__ractx.v0.Fatalf("event.name = %q, want cache.hit", __ractx.v33)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen128() {
	__ractx._ra6dec83bcStep129()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf125() {
	__ractx._ra6dec83bcIfInit127()
	if __ractx._ra6dec83bcCond126() {
		__ractx._ra6dec83bcThen128()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond131() bool {
	return __ractx.v34 != nil
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit132() {
	_, __ractx.v34 = strconv.ParseInt(stringField(__ractx.v0, __ractx.v32, "timeUnixNano"), 10, 64)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep134() {
	__ractx.v0.Fatalf("event.timeUnixNano is invalid: %v", __ractx.v32["timeUnixNano"])
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen133() {
	__ractx._ra6dec83bcStep134()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf130() {
	__ractx._ra6dec83bcIfInit132()
	if __ractx._ra6dec83bcCond131() {
		__ractx._ra6dec83bcThen133()
	}
}
