package telemetry

import "net/http"

func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit34() {
	__ractx.v11 = stringField(__ractx.v0, __ractx.v8, "kind")
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step36() {
	__ractx.v0.Fatalf("kind = %q, want SPAN_KIND_SERVER", __ractx.v11)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then35() {
	__ractx._raf8e3b6f6Step36()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If32() {
	__ractx._raf8e3b6f6IfInit34()
	if __ractx._raf8e3b6f6Cond33() {
		__ractx._raf8e3b6f6Then35()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond38() bool {
	return stringField(__ractx.v0, __ractx.v8, "traceId") == "" || stringField(__ractx.v0, __ractx.v8, "spanId") == ""
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step40() {
	__ractx.v0.Fatalf("missing valid IDs: %v", __ractx.v8)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then39() {
	__ractx._raf8e3b6f6Step40()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If37() {
	if __ractx._raf8e3b6f6Cond38() {
		__ractx._raf8e3b6f6Then39()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond42() bool {
	return __ractx.v12 != http.MethodGet
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit43() {
	__ractx.v12 = attributeValue(__ractx.v0, __ractx.v8, "http.request.method")
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step45() {
	__ractx.v0.Fatalf("http.request.method = %q, want GET", __ractx.v12)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then44() {
	__ractx._raf8e3b6f6Step45()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If41() {
	__ractx._raf8e3b6f6IfInit43()
	if __ractx._raf8e3b6f6Cond42() {
		__ractx._raf8e3b6f6Then44()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond47() bool {
	return __ractx.v13 != "/broken"
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit48() {
	__ractx.v13 = attributeValue(__ractx.v0, __ractx.v8, "url.path")
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step50() {
	__ractx.v0.Fatalf("url.path = %q, want /broken", __ractx.v13)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then49() {
	__ractx._raf8e3b6f6Step50()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If46() {
	__ractx._raf8e3b6f6IfInit48()
	if __ractx._raf8e3b6f6Cond47() {
		__ractx._raf8e3b6f6Then49()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond52() bool {
	return __ractx.v14 != "bad"
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit53() {
	__ractx.v14 = attributeValue(__ractx.v0, __ractx.v8, "reassay.component")
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step55() {
	__ractx.v0.Fatalf("reassay.component = %q, want bad", __ractx.v14)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then54() {
	__ractx._raf8e3b6f6Step55()
}
