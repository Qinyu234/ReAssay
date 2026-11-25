package telemetry

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf98() {
	__ractx._ra500ab9bdIfInit100()
	if __ractx._ra500ab9bdCond99() {
		__ractx._ra500ab9bdThen101()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond104() bool {
	return __ractx.v27 != "span"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit105() {
	__ractx.v27 = otlpAttributeText(__ractx.v0, __ractx.v22, "langfuse.observation.type")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep107() {
	__ractx.v0.Fatalf("session.send langfuse.observation.type = %q, want span", __ractx.v27)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen106() {
	__ractx._ra500ab9bdStep107()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf103() {
	__ractx._ra500ab9bdIfInit105()
	if __ractx._ra500ab9bdCond104() {
		__ractx._ra500ab9bdThen106()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond109() bool {
	return __ractx.v28 != "generation"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit110() {
	__ractx.v28 = otlpAttributeText(__ractx.v0, __ractx.v24, "langfuse.observation.type")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep112() {
	__ractx.v0.Fatalf("model.chat langfuse.observation.type = %q, want generation", __ractx.v28)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen111() {
	__ractx._ra500ab9bdStep112()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf108() {
	__ractx._ra500ab9bdIfInit110()
	if __ractx._ra500ab9bdCond109() {
		__ractx._ra500ab9bdThen111()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond114() bool {
	return __ractx.v29 != "chat"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit115() {
	__ractx.v29 = otlpAttributeText(__ractx.v0, __ractx.v24, "gen_ai.operation.name")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep117() {
	__ractx.v0.Fatalf("gen_ai.operation.name = %q, want chat", __ractx.v29)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen116() {
	__ractx._ra500ab9bdStep117()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf113() {
	__ractx._ra500ab9bdIfInit115()
	if __ractx._ra500ab9bdCond114() {
		__ractx._ra500ab9bdThen116()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond119() bool {
	return __ractx.v30 != "claude-sonnet-4"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit120() {
	__ractx.v30 = otlpAttributeText(__ractx.v0, __ractx.v24, "gen_ai.response.model")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep122() {
	__ractx.v0.Fatalf("gen_ai.response.model = %q, want claude-sonnet-4", __ractx.v30)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen121() {
	__ractx._ra500ab9bdStep122()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf118() {
	__ractx._ra500ab9bdIfInit120()
	if __ractx._ra500ab9bdCond119() {
		__ractx._ra500ab9bdThen121()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep123() {
	__ractx.v31 = findOTLPAttribute(__ractx.v0, __ractx.v24, "http.status_code")
}
