package telemetry

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep80() {
	__ractx.v24, __ractx.v23 = __ractx.v21["model.chat"]
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond82() bool {
	return !__ractx.v23
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep84() {
	__ractx.v0.Fatalf("OTLP is missing model.chat: %+v", __ractx.v21)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen83() {
	__ractx._ra500ab9bdStep84()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf81() {
	if __ractx._ra500ab9bdCond82() {
		__ractx._ra500ab9bdThen83()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond86() bool {
	return _raAny(func() bool {
		return __ractx.v22.TraceID == ""
	}, func() bool {
		return __ractx.v22.SpanID ==
			""
	}, func() bool {
		return __ractx.v24.TraceID != __ractx.v22.TraceID
	}, func() bool {
		return __ractx.v24.ParentSpanID != __ractx.v22.SpanID
	})
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep88() {
	__ractx.v0.Fatalf("parent/child relationship is wrong: send=%+v chat=%+v", __ractx.v22, __ractx.v24)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen87() {
	__ractx._ra500ab9bdStep88()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf85() {
	if __ractx._ra500ab9bdCond86() {
		__ractx._ra500ab9bdThen87()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond90() bool {
	return __ractx.v22.Kind != "SPAN_KIND_SERVER" || __ractx.v24.Kind != "SPAN_KIND_SERVER"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep92() {
	__ractx.v0.Fatalf("kind = %q/%q, want SPAN_KIND_SERVER", __ractx.v22.Kind, __ractx.v24.Kind)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen91() {
	__ractx._ra500ab9bdStep92()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf89() {
	if __ractx._ra500ab9bdCond90() {
		__ractx._ra500ab9bdThen91()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond94() bool {
	return __ractx.v25 != "sess-42"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit95() {
	__ractx.v25 = otlpAttributeText(__ractx.v0, __ractx.v22, "langfuse.session.id")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep97() {
	__ractx.v0.Fatalf("session.send langfuse.session.id = %q, want sess-42", __ractx.v25)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen96() {
	__ractx._ra500ab9bdStep97()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf93() {
	__ractx._ra500ab9bdIfInit95()
	if __ractx._ra500ab9bdCond94() {
		__ractx._ra500ab9bdThen96()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond99() bool {
	return __ractx.v26 != "session.send"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit100() {
	__ractx.v26 = otlpAttributeText(__ractx.v0, __ractx.v22, "langfuse.trace.name")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep102() {
	__ractx.v0.Fatalf("langfuse.trace.name = %q, want session.send", __ractx.v26)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen101() {
	__ractx._ra500ab9bdStep102()
}
