package telemetry

import (
	"context"
	"os"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf26() {
	__ractx._ra6dec83bcIfInit28()
	if __ractx._ra6dec83bcCond27() {
		__ractx._ra6dec83bcThen29()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcLoop25() {
	__ractx._ra6dec83bcIf26()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcRange23() {
	__ractx._ra6dec83bcRangeValue24()
	for _, __ractx.v9 = range __ractx.t36 {
		if _ra6dec83bcRunLoop(1, func() {
			__ractx._ra6dec83bcLoop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond32() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIfInit33() {
	_, __ractx.v11 = os.Stat(__ractx.v4)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep35() {
	__ractx.v0.Fatalf("trace file does not exist: %v", __ractx.v11)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen34() {
	__ractx._ra6dec83bcStep35()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf31() {
	__ractx._ra6dec83bcIfInit33()
	if __ractx._ra6dec83bcCond32() {
		__ractx._ra6dec83bcThen34()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep36() {
	__ractx.v12, __ractx.v13 = __ractx.v2.Start(context.Background(),
		"root", trace.SpanKindServer, attribute.String("http.route",
			"/x"), attribute.Int64("http.status_code", 201), attribute.Bool("ok", true))
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond38() bool {
	return From(__ractx.v12) != __ractx.v2
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep40() {
	__ractx.v0.Fatalf("From(ctx) did not return the current recorder")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen39() {
	__ractx._ra6dec83bcStep40()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf37() {
	if __ractx._ra6dec83bcCond38() {
		__ractx._ra6dec83bcThen39()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep41() {
	__ractx.v14, __ractx.v15 = TraceIDs(__ractx.v12)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcCond43() bool {
	return __ractx.v14 == "" || __ractx.v15 == ""
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep45() {
	__ractx.v0.Fatalf("TraceIDs are empty: %q %q", __ractx.v14, __ractx.v15)
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcThen44() {
	__ractx._ra6dec83bcStep45()
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcIf42() {
	if __ractx._ra6dec83bcCond43() {
		__ractx._ra6dec83bcThen44()
	}
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep46() {
	__ractx.v13.SetStatus(codes.Ok, "")
}
func (__ractx *_ra6dec83bcCtx) _ra6dec83bcStep47() {
	__ractx.v13.AddEvent("cache.hit")
}
