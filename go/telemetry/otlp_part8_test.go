package telemetry

import "encoding/base64"

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep37() {
	__ractx.v0.Fatalf("local JSONL line count = %d, want 2", len(__ractx.v12))
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen36() {
	__ractx._ra500ab9bdStep37()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf34() {
	if __ractx._ra500ab9bdCond35() {
		__ractx._ra500ab9bdThen36()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond39() bool {
	return __ractx.v13 != "sess-42"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit40() {
	__ractx.v13 = attributeValue(__ractx.v0, __ractx.v12["session.send"], "session.id")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep42() {
	__ractx.v0.Fatalf("local session.id = %q, want sess-42", __ractx.v13)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen41() {
	__ractx._ra500ab9bdStep42()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf38() {
	__ractx._ra500ab9bdIfInit40()
	if __ractx._ra500ab9bdCond39() {
		__ractx._ra500ab9bdThen41()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep43() {
	__ractx.v14 = waitForOTLPRequest(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond45() bool {
	return __ractx.v14.path != "/api/public/otel/v1/traces"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep47() {
	__ractx.v0.Fatalf("request path = %q, want /api/public/otel/v1/traces", __ractx.v14.path)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen46() {
	__ractx._ra500ab9bdStep47()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf44() {
	if __ractx._ra500ab9bdCond45() {
		__ractx._ra500ab9bdThen46()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep48() {
	__ractx.v15 = "Basic " + base64.StdEncoding.EncodeToString([]byte("pk-lf-test:sk-lf-test"))
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond50() bool {
	return __ractx.v16 != __ractx.v15
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit51() {
	__ractx.v16 = __ractx.v14.header.Get("Authorization")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep53() {
	__ractx.v0.Fatalf("Authorization = %q, want %q", __ractx.v16, __ractx.v15)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen52() {
	__ractx._ra500ab9bdStep53()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf49() {
	__ractx._ra500ab9bdIfInit51()
	if __ractx._ra500ab9bdCond50() {
		__ractx._ra500ab9bdThen52()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond55() bool {
	return __ractx.v17 != "4"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit56() {
	__ractx.v17 = __ractx.v14.header.Get("x-langfuse-ingestion-version")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep58() {
	__ractx.v0.Fatalf("x-langfuse-ingestion-version = %q, want 4", __ractx.v17)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen57() {
	__ractx._ra500ab9bdStep58()
}
