package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func (r *Recorder) Start(ctx context.Context, name string,
	kind trace.SpanKind, attrs ...attribute.KeyValue) (result1 context.Context, result2 trace.Span) {
	__ractx := &_rab4f0d60dCtx{v0: r, v1: ctx, v2: name, v3: kind, v4: attrs}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_rab4f0d60dRecoverReturn(value)
	}()
	defer func() {
		_rab4f0d60dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab4f0d60dCtx struct {
	v0     *Recorder
	v1     context.Context
	v2     string
	v3     trace.SpanKind
	v4     []attribute.KeyValue
	t5     context.Context
	t6     trace.Span
	v7     *Recorder
	v8     trace.Tracer
	defers []func()
}

func (__ractx *_rab4f0d60dCtx) _rab4f0d60dCond2() bool {
	return __ractx.v1 == nil
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dStep4() {
	__ractx.v1 = context.Background()
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dThen3() {
	__ractx._rab4f0d60dStep4()
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dIf1() {
	if __ractx._rab4f0d60dCond2() {
		__ractx._rab4f0d60dThen3()
	}
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dStep5() {
	__ractx.v7 = __ractx.v0
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dCond7() bool {
	return __ractx.v7 == nil
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dStep9() {
	__ractx.v7 = noopRecorder
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dThen8() {
	__ractx._rab4f0d60dStep9()
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dIf6() {
	if __ractx._rab4f0d60dCond7() {
		__ractx._rab4f0d60dThen8()
	}
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dStep10() {
	__ractx.v1 = context.WithValue(__ractx.v1, recorderKey{}, __ractx.v7)
	__ractx.v8 = __ractx.v7.tracer
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dCond12() bool {
	return __ractx.v8 == nil
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dStep14() {
	__ractx.v8 = noopRecorder.tracer
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dThen13() {
	__ractx._rab4f0d60dStep14()
}
func (__ractx *_rab4f0d60dCtx) _rab4f0d60dIf11() {
	if __ractx._rab4f0d60dCond12() {
		__ractx._rab4f0d60dThen13()
	}
}
func (__ractx *_rab4f0d60dCtx) execute() {
	__ractx._rab4f0d60dIf1()
	__ractx._rab4f0d60dStep5()
	__ractx._rab4f0d60dIf6()
	__ractx._rab4f0d60dStep10()
	__ractx._rab4f0d60dIf11()
	{
		__ractx.t5, __ractx.t6 = __ractx.v8.Start(__ractx.v1,
			__ractx.v2, trace.WithSpanKind(__ractx.v3), trace.WithAttributes(__ractx.v4...))
		panic(_rab4f0d60dReturn)
	}
}

var _rab4f0d60dReturn = &struct{}{}
