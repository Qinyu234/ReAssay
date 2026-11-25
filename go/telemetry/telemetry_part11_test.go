package telemetry

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func TestParentChildSpans(t *testing.T) {
	__ractx := &_raeccf1c57Ctx{v0: t}
	defer func() {
		value := recover()
		_raeccf1c57RecoverReturn(value)
	}()
	defer func() {
		_raeccf1c57RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raeccf1c57Ctx struct {
	v0     *testing.T
	v1     *Recorder
	v2     error
	v3     context.Context
	v4     trace.Span
	v5     string
	v6     string
	v7     context.Context
	v8     trace.Span
	v9     string
	v10    string
	v11    error
	v12    map[string]map[string]any
	v13    map[string]any
	v14    map[string]any
	v15    string
	v16    string
	v17    string
	v18    bool
	v19    string
	defers []func()
}

func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step1() {
	__ractx.v1, __ractx.v2 = Open(__ractx.v0.TempDir())
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step5() {
	__ractx.v0.Fatalf("Open: %v", __ractx.v2)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then4() {
	__ractx._raeccf1c57Step5()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If2() {
	if __ractx._raeccf1c57Cond3() {
		__ractx._raeccf1c57Then4()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step6() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Start(context.Background(), "root", trace.SpanKindServer)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step7() {
	__ractx.v5, __ractx.v6 = TraceIDs(__ractx.v3)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step8() {
	__ractx.v7, __ractx.v8 = __ractx.v1.Start(__ractx.v3, "child", trace.SpanKindClient)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step9() {
	__ractx.v9, __ractx.v10 = TraceIDs(__ractx.v7)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond11() bool {
	return __ractx.v9 != __ractx.v5
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step13() {
	__ractx.v0.Fatalf("child traceId = %q, want %q", __ractx.v9, __ractx.v5)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then12() {
	__ractx._raeccf1c57Step13()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If10() {
	if __ractx._raeccf1c57Cond11() {
		__ractx._raeccf1c57Then12()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step14() {
	__ractx.v8.SetStatus(codes.Error, "boom")
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step15() {
	__ractx.v8.End()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step16() {
	__ractx.v4.End()
}
