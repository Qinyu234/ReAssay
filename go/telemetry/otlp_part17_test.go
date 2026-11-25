package telemetry

func (__ractx *_radf0df408Ctx) _radf0df408Then34() {
	__ractx._radf0df408Step35()
}
func (__ractx *_radf0df408Ctx) _radf0df408If31() {
	__ractx._radf0df408IfInit33()
	if __ractx._radf0df408Cond32() {
		__ractx._radf0df408Then34()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Step36() {
	__ractx.v12 = otlpTestSpans(__ractx.v0, decodeOTLPPayload(__ractx.v0, __ractx.v9.body))
}
func (__ractx *_radf0df408Ctx) _radf0df408Step37() {
	__ractx.v13, __ractx.v14 = __ractx.v12["tool.execute"]
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond39() bool {
	return !__ractx.v14
}
func (__ractx *_radf0df408Ctx) _radf0df408Step41() {
	__ractx.v0.Fatalf("OTLP is missing tool.execute: %+v", __ractx.v12)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then40() {
	__ractx._radf0df408Step41()
}
func (__ractx *_radf0df408Ctx) _radf0df408If38() {
	if __ractx._radf0df408Cond39() {
		__ractx._radf0df408Then40()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond43() bool {
	return __ractx.v15 != "tool"
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit44() {
	__ractx.v15 = otlpAttributeText(__ractx.v0, __ractx.v13, "langfuse.observation.type")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step46() {
	__ractx.v0.Fatalf("tool langfuse.observation.type = %q, want tool", __ractx.v15)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then45() {
	__ractx._radf0df408Step46()
}
func (__ractx *_radf0df408Ctx) _radf0df408If42() {
	__ractx._radf0df408IfInit44()
	if __ractx._radf0df408Cond43() {
		__ractx._radf0df408Then45()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond48() bool {
	return __ractx.v16 != "sess-tool"
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit49() {
	__ractx.v16 = otlpAttributeText(__ractx.v0, __ractx.v13, "session.id")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step51() {
	__ractx.v0.Fatalf("tool session.id = %q, want sess-tool", __ractx.v16)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then50() {
	__ractx._radf0df408Step51()
}
func (__ractx *_radf0df408Ctx) _radf0df408If47() {
	__ractx._radf0df408IfInit49()
	if __ractx._radf0df408Cond48() {
		__ractx._radf0df408Then50()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond53() bool {
	return __ractx.v17 != "sess-tool"
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit54() {
	__ractx.v17 = otlpAttributeText(__ractx.v0, __ractx.v13, "langfuse.session.id")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step56() {
	__ractx.v0.Fatalf("tool langfuse.session.id = %q, want sess-tool", __ractx.v17)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then55() {
	__ractx._radf0df408Step56()
}
