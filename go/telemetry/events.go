package telemetry

import (
	"strconv"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func eventRecords(events []sdktrace.Event) []spanEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]spanEvent, 0, len(events))
	for _, event := range events {
		out = append(out, spanEvent{Name: event.Name, TimeUnixNano: strconv.FormatInt(event.Time.UnixNano(), 10)})
	}
	return out
}
func spanKindText(kind trace.SpanKind) (result1 string) {
	__ractx := &_ra344a311bCtx{v0: kind}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra344a311bRecoverReturn(value)
	}()
	defer func() {
		_ra344a311bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra344a311bCtx struct {
	v0     trace.SpanKind
	t1     string
	defers []func()
	t3     trace.SpanKind
}

func (__ractx *_ra344a311bCtx) _ra344a311bCase2() bool {
	return __ractx.t3 == trace.SpanKindServer
}
func (__ractx *_ra344a311bCtx) _ra344a311bCaseBody3() {
	{
		__ractx.t1 = "SPAN_KIND_SERVER"
		panic(_ra344a311bReturn)
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase4() bool {
	return __ractx.t3 == trace.SpanKindClient
}
func (__ractx *_ra344a311bCtx) _ra344a311bCaseBody5() {
	{
		__ractx.t1 = "SPAN_KIND_CLIENT"
		panic(_ra344a311bReturn)
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase6() bool {
	return __ractx.t3 == trace.SpanKindProducer
}
func (__ractx *_ra344a311bCtx) _ra344a311bCaseBody7() {
	{
		__ractx.t1 = "SPAN_KIND_PRODUCER"
		panic(_ra344a311bReturn)
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase8() bool {
	return __ractx.t3 == trace.SpanKindConsumer
}
func (__ractx *_ra344a311bCtx) _ra344a311bCaseBody9() {
	{
		__ractx.t1 = "SPAN_KIND_CONSUMER"
		panic(_ra344a311bReturn)
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase10() bool {
	return __ractx.t3 == trace.SpanKindInternal
}
func (__ractx *_ra344a311bCtx) _ra344a311bCaseBody11() {
	{
		__ractx.t1 = "SPAN_KIND_INTERNAL"
		panic(_ra344a311bReturn)
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bSwitchDefault12() {
	{
		__ractx.t1 = "SPAN_KIND_UNSPECIFIED"
		panic(_ra344a311bReturn)
	}
}
func (__ractx *_ra344a311bCtx) _ra344a311bCase13() {
	if __ractx._ra344a311bCase10() {
		__ractx._ra344a311bCaseBody11()
		return
	} else {
		__ractx._ra344a311bSwitchDefault12()
	}
}
