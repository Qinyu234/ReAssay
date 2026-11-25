package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func (__ractx *_radf0df408Ctx) _radf0df408If9() {
	__ractx._radf0df408IfInit11()
	if __ractx._radf0df408Cond10() {
		__ractx._radf0df408Then12()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Step14() {
	_, __ractx.v7 = __ractx.v3.Start(context.Background(),
		"tool.execute", trace.SpanKindInternal, attribute.String("reassay.session_id",
			"sess-tool"), attribute.String("tool.name", "bash"), attribute.String("tool.call_id", "call-1"))
}
func (__ractx *_radf0df408Ctx) _radf0df408Step15() {
	__ractx.v7.End()
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit18() {
	__ractx.v8 = __ractx.v3.Close()
}
func (__ractx *_radf0df408Ctx) _radf0df408Step20() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v8)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then19() {
	__ractx._radf0df408Step20()
}
func (__ractx *_radf0df408Ctx) _radf0df408If16() {
	__ractx._radf0df408IfInit18()
	if __ractx._radf0df408Cond17() {
		__ractx._radf0df408Then19()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Step21() {
	__ractx.v9 = waitForOTLPRequest(__ractx.v0, __ractx.v2)
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond23() bool {
	return __ractx.v9.path != "/collector/v1/traces"
}
func (__ractx *_radf0df408Ctx) _radf0df408Step25() {
	__ractx.v0.Fatalf("request path = %q, want /collector/v1/traces", __ractx.v9.path)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then24() {
	__ractx._radf0df408Step25()
}
func (__ractx *_radf0df408Ctx) _radf0df408If22() {
	if __ractx._radf0df408Cond23() {
		__ractx._radf0df408Then24()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond27() bool {
	return __ractx.v10 != ""
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit28() {
	__ractx.v10 = __ractx.v9.header.Get("Authorization")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step30() {
	__ractx.v0.Fatalf("generic OTLP should not carry Authorization: %q", __ractx.v10)
}
func (__ractx *_radf0df408Ctx) _radf0df408Then29() {
	__ractx._radf0df408Step30()
}
func (__ractx *_radf0df408Ctx) _radf0df408If26() {
	__ractx._radf0df408IfInit28()
	if __ractx._radf0df408Cond27() {
		__ractx._radf0df408Then29()
	}
}
func (__ractx *_radf0df408Ctx) _radf0df408Cond32() bool {
	return __ractx.v11 != ""
}
func (__ractx *_radf0df408Ctx) _radf0df408IfInit33() {
	__ractx.v11 = __ractx.v9.header.Get("x-langfuse-ingestion-version")
}
func (__ractx *_radf0df408Ctx) _radf0df408Step35() {
	__ractx.v0.Fatalf("generic OTLP should not carry Langfuse headers: %q", __ractx.v11)
}
