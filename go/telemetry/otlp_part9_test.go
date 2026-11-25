package telemetry

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf54() {
	__ractx._ra500ab9bdIfInit56()
	if __ractx._ra500ab9bdCond55() {
		__ractx._ra500ab9bdThen57()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond60() bool {
	return __ractx.v18 != "application/json"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit61() {
	__ractx.v18 = __ractx.v14.header.Get("Content-Type")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep63() {
	__ractx.v0.Fatalf("Content-Type = %q, want application/json", __ractx.v18)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen62() {
	__ractx._ra500ab9bdStep63()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf59() {
	__ractx._ra500ab9bdIfInit61()
	if __ractx._ra500ab9bdCond60() {
		__ractx._ra500ab9bdThen62()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep64() {
	__ractx.v19 = decodeOTLPPayload(__ractx.v0, __ractx.v14.body)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond66() bool {
	return __ractx.v20 != "reassay"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit67() {
	__ractx.v20 = otlpAttributeText(__ractx.v0, otlpTestSpan{Name: "resource",
		Attributes: __ractx.v19.ResourceSpans[0].Resource.Attributes}, "service.name")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep69() {
	__ractx.v0.Fatalf("service.name = %q, want reassay", __ractx.v20)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen68() {
	__ractx._ra500ab9bdStep69()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf65() {
	__ractx._ra500ab9bdIfInit67()
	if __ractx._ra500ab9bdCond66() {
		__ractx._ra500ab9bdThen68()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep70() {
	__ractx.v21 = otlpTestSpans(__ractx.v0, __ractx.v19)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond72() bool {
	return len(__ractx.v21) != 2
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep74() {
	__ractx.v0.Fatalf("OTLP span count = %d, want 2", len(__ractx.v21))
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen73() {
	__ractx._ra500ab9bdStep74()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf71() {
	if __ractx._ra500ab9bdCond72() {
		__ractx._ra500ab9bdThen73()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep75() {
	__ractx.v22, __ractx.v23 = __ractx.v21["session.send"]
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond77() bool {
	return !__ractx.v23
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep79() {
	__ractx.v0.Fatalf("OTLP is missing session.send: %+v", __ractx.v21)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen78() {
	__ractx._ra500ab9bdStep79()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf76() {
	if __ractx._ra500ab9bdCond77() {
		__ractx._ra500ab9bdThen78()
	}
}
