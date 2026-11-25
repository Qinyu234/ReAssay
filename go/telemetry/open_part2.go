package telemetry

import (
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep14() {
	__ractx.v11 = &spanExporter{recorder: __ractx.v10}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep15() {
	__ractx.v12 = []sdktrace.TracerProviderOption{sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sdktrace.NewSimpleSpanProcessor(__ractx.v11))}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bCond17() bool {
	return __ractx.v9.endpoint != ""
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep19() {
	__ractx.v10.remote = newRemoteExporter(__ractx.v10, __ractx.v9)
	__ractx.v12 = append(__ractx.v12,
		sdktrace.WithSpanProcessor(sdktrace.NewBatchSpanProcessor(__ractx.v10.remote,
			sdktrace.WithMaxQueueSize(512), sdktrace.WithMaxExportBatchSize(128),
			sdktrace.WithBatchTimeout(2*time.Second), sdktrace.WithExportTimeout(remoteTimeout))))
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bThen18() {
	__ractx._ra3ce4f3bStep19()
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bIf16() {
	if __ractx._ra3ce4f3bCond17() {
		__ractx._ra3ce4f3bThen18()
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep20() {
	__ractx.v10.provider = sdktrace.NewTracerProvider(__ractx.v12...)
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep21() {
	__ractx.v10.tracer = __ractx.v10.provider.Tracer(tracerName)
}
func (__ractx *_ra3ce4f3bCtx) execute() {
	__ractx._ra3ce4f3bIf1()
	__ractx._ra3ce4f3bStep4()
	__ractx._ra3ce4f3bIf5()
	__ractx._ra3ce4f3bStep9()
	__ractx._ra3ce4f3bIf10()
	__ractx._ra3ce4f3bStep13()
	__ractx._ra3ce4f3bStep14()
	__ractx._ra3ce4f3bStep15()
	__ractx._ra3ce4f3bIf16()
	__ractx._ra3ce4f3bStep20()
	__ractx._ra3ce4f3bStep21()
	{
		__ractx.t1, __ractx.t2 = __ractx.v10, nil
		panic(_ra3ce4f3bReturn)
	}
}

var _ra3ce4f3bReturn = &struct{}{}

type _ra3ce4f3bLoop struct {
	id        int
	breakLoop bool
}

func _ra3ce4f3bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3ce4f3bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3ce4f3bReturn {
		panic(value)
	}
}
func _ra3ce4f3bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3ce4f3bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3ce4f3bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3ce4f3bLoop)
	if !_ra3ce4f3bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3ce4f3bLoopMatches(signal _ra3ce4f3bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
