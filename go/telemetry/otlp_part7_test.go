package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen15() {
	__ractx._ra500ab9bdStep16()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf12() {
	__ractx._ra500ab9bdIfInit14()
	if __ractx._ra500ab9bdCond13() {
		__ractx._ra500ab9bdThen15()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond18() bool {
	return __ractx.v7 != ""
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit19() {
	__ractx.v7 = __ractx.v3.RemoteDisabled()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep21() {
	__ractx.v0.Fatalf("RemoteDisabled = %q, want empty", __ractx.v7)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen20() {
	__ractx._ra500ab9bdStep21()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf17() {
	__ractx._ra500ab9bdIfInit19()
	if __ractx._ra500ab9bdCond18() {
		__ractx._ra500ab9bdThen20()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep22() {
	__ractx.v8, __ractx.v9 = __ractx.v3.Start(context.Background(),
		"session.send", trace.SpanKindServer, attribute.String("session.id", "sess-42"))
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep23() {
	_, __ractx.v10 = __ractx.v3.Start(__ractx.v8, "model.chat",
		trace.SpanKindServer, attribute.String("gen_ai.request.model",
			"claude-sonnet-4"), attribute.Int("http.status_code", 200),
		attribute.Int("gen_ai.usage.input_tokens", 10),
		attribute.Int("gen_ai.usage.output_tokens", 5),
		attribute.Int("gen_ai.usage.cache_read.input_tokens", 3),
		attribute.Int("gen_ai.usage.cache_creation.input_tokens",
			2), attribute.Int("gen_ai.usage.reasoning.output_tokens", 1))
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep24() {
	__ractx.v10.SetStatus(codes.Ok, "")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep25() {
	__ractx.v10.AddEvent("cache.hit")
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep26() {
	__ractx.v10.End()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep27() {
	__ractx.v9.End()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond29() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit30() {
	__ractx.v11 = __ractx.v3.Close()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep32() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v11)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen31() {
	__ractx._ra500ab9bdStep32()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf28() {
	__ractx._ra500ab9bdIfInit30()
	if __ractx._ra500ab9bdCond29() {
		__ractx._ra500ab9bdThen31()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep33() {
	__ractx.v12 = recordsByName(__ractx.v0, __ractx.v3.Path())
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond35() bool {
	return len(__ractx.v12) != 2
}
